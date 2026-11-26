package byobsync

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"golang.org/x/crypto/pbkdf2"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

const (
	e2eeSaltLen    = 16
	e2eeKeyLen     = 32
	e2eePBKDF2Iter = 600000

	// Payload format: a 4-byte big-endian PBKDF2 iteration count, then salt|nonce|ciphertext.
	payloadVersionKDF = 2

	minAcceptedIterations = 100_000
	maxAcceptedIterations = 5_000_000
)

var (
	// ErrUnencryptedRemote is returned when a passphrase is configured but the remote bundle is
	// not (properly) encrypted. Accepting it would let a compromised endpoint inject content.
	ErrUnencryptedRemote = errors.New("remote BYOB bundle is not end-to-end encrypted although an E2EE passphrase is configured; refusing to import")

	// ErrPassphraseRequired is returned when the remote bundle is encrypted but no passphrase is set.
	ErrPassphraseRequired = errors.New("remote BYOB bundle is end-to-end encrypted; configure your E2EE passphrase in Settings")
)

type encryptedEnvelope struct {
	Collections  []domain.Collection  `json:"collections"`
	Folders      []domain.Folder      `json:"folders"`
	Requests     []domain.Request     `json:"requests"`
	Environments []domain.Environment `json:"environments"`
}

// EncryptBundle seals workspace entities using AES-256-GCM with a PBKDF2-SHA256 key
// derived from passphrase. If passphrase is empty, bundle is returned unmodified.
func EncryptBundle(bundle SyncBundle, passphrase string) (SyncBundle, error) {
	if strings.TrimSpace(passphrase) == "" {
		return bundle, nil
	}

	plain, err := json.Marshal(encryptedEnvelope{
		Collections:  bundle.Collections,
		Folders:      bundle.Folders,
		Requests:     bundle.Requests,
		Environments: bundle.Environments,
	})
	if err != nil {
		return SyncBundle{}, err
	}

	salt := make([]byte, e2eeSaltLen)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return SyncBundle{}, err
	}

	gcm, err := newGCM(passphrase, salt, e2eePBKDF2Iter)
	if err != nil {
		return SyncBundle{}, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return SyncBundle{}, err
	}

	ciphertext := gcm.Seal(nil, nonce, plain, bundleAAD(bundle, payloadVersionKDF, e2eePBKDF2Iter))

	combined := make([]byte, 0, 4+len(salt)+len(nonce)+len(ciphertext))
	combined = binary.BigEndian.AppendUint32(combined, e2eePBKDF2Iter)
	combined = append(combined, salt...)
	combined = append(combined, nonce...)
	combined = append(combined, ciphertext...)

	return SyncBundle{
		Revision:          bundle.Revision,
		SyncedAt:          bundle.SyncedAt,
		Encrypted:         true,
		EncryptionVersion: payloadVersionKDF,
		EncryptedPayload:  base64.StdEncoding.EncodeToString(combined),
	}, nil
}

// DecryptBundle unseals an AES-256-GCM encrypted SyncBundle using passphrase.
//
// When a passphrase is configured, an unencrypted remote bundle is rejected with
// ErrUnencryptedRemote (the Encrypted flag is server-controlled, so it cannot be trusted to
// opt out of decryption). A completely empty bundle, as served by a fresh endpoint, is allowed.
// A successfully authenticated bundle must not roll the revision back (see ErrStaleRevision).
func DecryptBundle(bundle SyncBundle, passphrase string) (SyncBundle, error) {
	hasPassphrase := strings.TrimSpace(passphrase) != ""

	if !bundle.Encrypted || bundle.EncryptedPayload == "" {
		if hasPassphrase && !bundle.IsEmpty() {
			return SyncBundle{}, ErrUnencryptedRemote
		}

		return bundle, nil
	}

	if !hasPassphrase {
		return SyncBundle{}, ErrPassphraseRequired
	}

	raw, err := base64.StdEncoding.DecodeString(bundle.EncryptedPayload)
	if err != nil {
		return SyncBundle{}, fmt.Errorf("decode encrypted BYOB payload: %w", err)
	}

	version, iterations, raw, err := parsePayloadHeader(bundle.EncryptionVersion, raw)
	if err != nil {
		return SyncBundle{}, err
	}

	if len(raw) < e2eeSaltLen {
		return SyncBundle{}, errors.New("encrypted BYOB payload is truncated")
	}

	salt := raw[:e2eeSaltLen]

	gcm, err := newGCM(passphrase, salt, iterations)
	if err != nil {
		return SyncBundle{}, err
	}

	nonceSize := gcm.NonceSize()
	if len(raw) < e2eeSaltLen+nonceSize {
		return SyncBundle{}, errors.New("encrypted BYOB payload missing nonce")
	}

	nonce := raw[e2eeSaltLen : e2eeSaltLen+nonceSize]
	ciphertext := raw[e2eeSaltLen+nonceSize:]

	plain, err := gcm.Open(nil, nonce, ciphertext, bundleAAD(bundle, version, iterations))
	if err != nil {
		return SyncBundle{}, fmt.Errorf("decrypt BYOB bundle (wrong passphrase or tampered payload): %w", err)
	}

	// Revision and timestamp are authenticated only now, so rollback checks belong here.
	if err := revisions.accept(bundle.Revision); err != nil {
		return SyncBundle{}, err
	}

	var env encryptedEnvelope
	if err := json.Unmarshal(plain, &env); err != nil {
		return SyncBundle{}, err
	}

	bundle.Encrypted = false
	bundle.EncryptionVersion = 0
	bundle.EncryptedPayload = ""
	bundle.Collections = env.Collections
	bundle.Folders = env.Folders
	bundle.Requests = env.Requests
	bundle.Environments = env.Environments

	return bundle, nil
}

// parsePayloadHeader splits the optional KDF header off the decoded payload and bounds the
// iteration count so a hostile server cannot request an absurd amount of work.
func parsePayloadHeader(declared int, raw []byte) (version, iterations int, rest []byte, err error) {
	if declared != payloadVersionKDF {
		return 0, 0, nil, fmt.Errorf("unsupported BYOB encryption version %d", declared)
	}

	if len(raw) < 4 {
		return 0, 0, nil, errors.New("encrypted BYOB payload is truncated")
	}

	iterations = int(binary.BigEndian.Uint32(raw[:4]))
	if iterations < minAcceptedIterations || iterations > maxAcceptedIterations {
		return 0, 0, nil, fmt.Errorf("BYOB payload requests %d PBKDF2 iterations, outside the accepted range", iterations)
	}

	return payloadVersionKDF, iterations, raw[4:], nil
}

func newGCM(passphrase string, salt []byte, iterations int) (cipher.AEAD, error) {
	key := pbkdf2.Key([]byte(passphrase), salt, iterations, e2eeKeyLen, sha256.New)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	return cipher.NewGCM(block)
}

// bundleAAD binds revision, timestamp and the KDF cost to the ciphertext.
func bundleAAD(bundle SyncBundle, version, iterations int) []byte {
	stamp := bundle.SyncedAt.UTC().Format(time.RFC3339Nano)

	return []byte(fmt.Sprintf("v%d|%d|%s|%d", version, bundle.Revision, stamp, iterations))
}
