package httpx

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/url"
	"syscall"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// describeSendError turns the transport's technical failure into a message a user can act on.
// The original error stays wrapped, so errors.Is / errors.As keep working for callers.
func describeSendError(err error, req domain.Request) error {
	var (
		dnsErr   *net.DNSError
		opErr    *net.OpError
		unknown  x509.UnknownAuthorityError
		hostErr  x509.HostnameError
		certErr  x509.CertificateInvalidError
		verifyEr *tls.CertificateVerificationError
	)

	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return fmt.Errorf("the request timed out after %d ms; raise the timeout in the Transport tab if the server is just slow: %w",
			requestTimeout(req).Milliseconds(), err)

	case errors.Is(err, context.Canceled):
		return fmt.Errorf("the request was cancelled: %w", err)

	case errors.As(err, &verifyEr), errors.As(err, &unknown), errors.As(err, &hostErr), errors.As(err, &certErr):
		return fmt.Errorf("the server's certificate could not be verified (%s); turn off \"Verify SSL\" in this request's "+
			"Transport tab to continue anyway, or add the issuing CA certificate there: %w", certificateProblem(err), err)

	case errors.As(err, &dnsErr) && dnsErr.IsNotFound:
		return fmt.Errorf("could not find host %q (DNS lookup failed); check the URL and your network connection: %w", dnsErr.Name, err)

	case errors.Is(err, syscall.ECONNREFUSED), errors.Is(err, wsaConnRefused):
		target := hostOf(err)
		if errors.As(err, &opErr) && opErr.Addr != nil {
			target = opErr.Addr.String()
		}

		return fmt.Errorf("connection refused by %s; nothing is listening there (is the server running and the port right?): %w", target, err)
	}

	return fmt.Errorf("request failed: %w", err)
}

// wsaConnRefused is WSAECONNREFUSED, which Windows reports instead of syscall.ECONNREFUSED. On
// other platforms the value never occurs.
const wsaConnRefused = syscall.Errno(10061)

func certificateProblem(err error) string {
	var (
		unknown x509.UnknownAuthorityError
		host    x509.HostnameError
		invalid x509.CertificateInvalidError
	)

	switch {
	case errors.As(err, &unknown):
		return "signed by an unknown authority"
	case errors.As(err, &host):
		return host.Error()
	case errors.As(err, &invalid):
		switch invalid.Reason {
		case x509.Expired:
			return "the certificate has expired or is not yet valid"
		default:
			return invalid.Error()
		}
	}

	return "verification failed"
}

// hostOf extracts "host:port" from a *url.Error as a fallback description of the target.
func hostOf(err error) string {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		if u, perr := url.Parse(urlErr.URL); perr == nil {
			return u.Host
		}
	}

	return "the server"
}
