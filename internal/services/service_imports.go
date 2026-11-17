package services

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

// maxArchiveBytes caps the size of a .tapa archive accepted from a file or a string.
const maxArchiveBytes = 20 << 20

// ImportCURL parses a curl command into a request (not saved).
func (s *ImportExportService) ImportCURL(curlCmd string) (domain.Request, error) {
	return s.interchange.ParseCURL(curlCmd)
}

// ImportOpenAPIFile imports an OpenAPI/Swagger document as a new collection.
func (s *ImportExportService) ImportOpenAPIFile(ctx context.Context, rawSpec string, sourceName string) (domain.Collection, error) {
	col, folders, reqs, env, err := s.interchange.ParseOpenAPI([]byte(rawSpec), sourceName)
	if err != nil {
		return domain.Collection{}, err
	}

	return s.persistImportedBundle(ctx, col, folders, reqs, env)
}

// ImportOpenAPIURL downloads and imports an OpenAPI/Swagger document.
func (s *ImportExportService) ImportOpenAPIURL(ctx context.Context, specURL string) (domain.Collection, error) {
	col, folders, reqs, env, err := s.interchange.FetchOpenAPI(ctx, specURL)
	if err != nil {
		return domain.Collection{}, err
	}

	return s.persistImportedBundle(ctx, col, folders, reqs, env)
}

// ImportPostmanV21 imports a Postman Collection v2.1 document.
func (s *ImportExportService) ImportPostmanV21(ctx context.Context, rawJSON string) (domain.Collection, error) {
	col, folders, reqs, err := s.interchange.ParsePostman([]byte(rawJSON))
	if err != nil {
		return domain.Collection{}, err
	}

	return s.persistImportedBundle(ctx, col, folders, reqs, nil)
}

// ImportBrunoFile parses a Bruno .bru request (not saved).
func (s *ImportExportService) ImportBrunoFile(raw string, fileName string) (domain.Request, error) {
	return s.interchange.ParseBruno(raw, fileName)
}

// ImportHARFile imports a HAR capture as a new collection.
func (s *ImportExportService) ImportHARFile(ctx context.Context, rawJSON string) (domain.Collection, error) {
	col, reqs, err := s.interchange.ParseHAR([]byte(rawJSON))
	if err != nil {
		return domain.Collection{}, err
	}

	return s.persistImportedBundle(ctx, col, nil, reqs, nil)
}

// ImportInsomniaV4 imports an Insomnia v4 export.
func (s *ImportExportService) ImportInsomniaV4(ctx context.Context, rawJSON string) (domain.Collection, error) {
	col, folders, reqs, err := s.interchange.ParseInsomnia([]byte(rawJSON))
	if err != nil {
		return domain.Collection{}, err
	}

	return s.persistImportedBundle(ctx, col, folders, reqs, nil)
}

// ImportWSDLFile imports a WSDL 1.1 document into a collection of ready-to-send SOAP requests.
func (s *ImportExportService) ImportWSDLFile(ctx context.Context, rawWSDL string, sourceName string) (domain.Collection, error) {
	col, reqs, env, err := s.interchange.ParseWSDL([]byte(rawWSDL), sourceName)
	if err != nil {
		return domain.Collection{}, err
	}

	return s.persistImportedBundle(ctx, col, nil, reqs, env)
}

// ImportWSDLURL downloads a WSDL (e.g. https://host/service?wsdl) and imports its SOAP operations.
func (s *ImportExportService) ImportWSDLURL(ctx context.Context, wsdlURL string) (domain.Collection, error) {
	col, reqs, env, err := s.interchange.FetchWSDL(ctx, wsdlURL)
	if err != nil {
		return domain.Collection{}, err
	}

	return s.persistImportedBundle(ctx, col, nil, reqs, env)
}

// persistImportedBundle saves a freshly imported collection with its folders, requests and optional
// environment as one unit. The content is untrusted, so local file paths and external secret
// references are stripped first (see GetImportWarnings).
func (s *core) persistImportedBundle(
	ctx context.Context,
	col domain.Collection,
	folders []domain.Folder,
	reqs []domain.Request,
	env *domain.Environment,
) (domain.Collection, error) {
	b := ports.WorkspaceBundle{
		Collections: []domain.Collection{col},
		Folders:     folders,
		Requests:    reqs,
	}

	if env != nil {
		b.Environments = []domain.Environment{*env}
	}

	ensureBundleIDs(&b)
	s.setImportWarnings(sanitizeUntrusted(&b))
	clearLeftoverRedactions(&b)

	if err := s.saveBundle(ctx, b); err != nil {
		return domain.Collection{}, err
	}

	return b.Collections[0], nil
}

// ExportTapaArchive serializes the workspace into a portable .tapa archive with secrets redacted.
func (s *ImportExportService) ExportTapaArchive(ctx context.Context) (string, error) {
	owners, err := s.loadSecretOwners(ctx)
	if err != nil {
		return "", err
	}

	envs, err := s.ws(ctx).ListEnvironments(ctx)
	if err != nil {
		return "", err
	}

	examples, err := s.ws(ctx).ListExamples(ctx, "")
	if err != nil {
		return "", err
	}

	return s.interchange.ExportArchive(owners.cols, owners.folders, owners.reqs, envs, examples)
}

// ExportCollectionPostman renders a collection as a Postman Collection v2.1 JSON document (secrets redacted).
func (s *ImportExportService) ExportCollectionPostman(ctx context.Context, collectionID string) (string, error) {
	col, folders, reqs, err := s.collectionBundle(ctx, collectionID)
	if err != nil {
		return "", err
	}

	return s.interchange.ExportPostman(col, folders, reqs)
}

// ExportCollectionOpenAPI renders a collection as an OpenAPI 3.1 JSON document.
func (s *ImportExportService) ExportCollectionOpenAPI(ctx context.Context, collectionID string) (string, error) {
	col, _, reqs, err := s.collectionBundle(ctx, collectionID)
	if err != nil {
		return "", err
	}

	return s.interchange.ExportOpenAPI(col, reqs)
}

// ExportCollectionOpenAPIYAML renders a collection as an OpenAPI 3.1 YAML document.
func (s *ImportExportService) ExportCollectionOpenAPIYAML(ctx context.Context, collectionID string) (string, error) {
	col, _, reqs, err := s.collectionBundle(ctx, collectionID)
	if err != nil {
		return "", err
	}

	return s.interchange.ExportOpenAPIYAML(col, reqs)
}

func (s *core) collectionBundle(ctx context.Context, collectionID string) (domain.Collection, []domain.Folder, []domain.Request, error) {
	owners, err := s.loadSecretOwners(ctx)
	if err != nil {
		return domain.Collection{}, nil, nil, err
	}

	col, ok := findByID(owners.cols, collectionID, func(c *domain.Collection) string { return c.ID })
	if !ok {
		return domain.Collection{}, nil, nil, fmt.Errorf("collection %q not found", collectionID)
	}

	return col, owners.folders, owners.reqs, nil
}

// ImportTapaArchive imports a .tapa archive. Its content is untrusted and redacted: local secrets
// of entities with the same ID are kept, local file paths and external secret references in the
// archive are dropped (see GetImportWarnings).
func (s *ImportExportService) ImportTapaArchive(ctx context.Context, rawJSON string) (domain.WorkspaceSnapshot, error) {
	if len(rawJSON) > maxArchiveBytes {
		return domain.WorkspaceSnapshot{}, fmt.Errorf(".tapa archive exceeds %d MB limit", maxArchiveBytes>>20)
	}

	arc, err := s.interchange.ParseArchive([]byte(rawJSON))
	if err != nil {
		return domain.WorkspaceSnapshot{}, err
	}

	err = s.importUntrustedBundle(ctx, ports.WorkspaceBundle{
		Collections:  arc.Collections,
		Folders:      arc.Folders,
		Requests:     arc.Requests,
		Environments: arc.Environments,
	})
	if err != nil {
		return domain.WorkspaceSnapshot{}, err
	}

	s.importArchiveExamples(ctx, arc)

	return s.getWorkspaceSnapshot(ctx)
}

const (
	// maxImportedExamples bounds how many saved examples one archive can add.
	maxImportedExamples = 5000

	// maxImportedExampleBytes bounds a single example body; larger ones are skipped.
	maxImportedExampleBytes = 1 << 20
)

// importArchiveExamples stores the archive's saved response examples. Only examples that belong to
// a request in the same archive are taken, so a hand-edited archive cannot attach data to
// unrelated local requests. Problems are reported as import warnings, not as a failed import.
func (s *core) importArchiveExamples(ctx context.Context, arc domain.TapaArchive) {
	if len(arc.Examples) == 0 {
		return
	}

	inArchive := make(map[string]bool, len(arc.Requests))
	for _, r := range arc.Requests {
		inArchive[r.ID] = true
	}

	var (
		warnings importWarnings
		saved    int
	)

	for _, ex := range arc.Examples {
		switch {
		case saved >= maxImportedExamples:
			warnings.addf("skipped saved examples beyond the first %d", maxImportedExamples)

			s.appendImportWarnings(warnings.list())

			return
		case !inArchive[ex.RequestID]:
			continue
		case len(ex.Body) > maxImportedExampleBytes:
			warnings.addf("skipped saved example %s: its body is larger than %d MB", quote(ex.Name), maxImportedExampleBytes>>20)

			continue
		}

		if ex.ID == "" {
			ex.ID = newID("ex-")
		}

		if _, err := s.ws(ctx).SaveExample(ctx, ex); err != nil {
			warnings.addf("could not save example %s: %v", quote(ex.Name), err)

			continue
		}

		saved++
	}

	s.appendImportWarnings(warnings.list())
}

// ImportTapaArchiveFile imports a .tapa archive from disk (20 MB cap, .tapa extension only).
func (s *ImportExportService) ImportTapaArchiveFile(ctx context.Context, path string) (domain.WorkspaceSnapshot, error) {
	// One-shot: the path must have been handed to the app as a launch argument, so the UI cannot
	// be coaxed into reading arbitrary files, and a confirmed import cannot be replayed.
	if !s.takeLaunchArchive(path) {
		return domain.WorkspaceSnapshot{}, fmt.Errorf("%q was not provided as a launch argument", path)
	}

	if !strings.HasSuffix(strings.ToLower(path), ".tapa") {
		return domain.WorkspaceSnapshot{}, fmt.Errorf("%q is not a .tapa archive", path)
	}

	f, err := os.Open(path)
	if err != nil {
		return domain.WorkspaceSnapshot{}, fmt.Errorf("open .tapa archive %q: %w", path, err)
	}

	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return domain.WorkspaceSnapshot{}, err
	}

	if !info.Mode().IsRegular() {
		return domain.WorkspaceSnapshot{}, fmt.Errorf("%q is not a regular file", path)
	}

	raw, err := io.ReadAll(io.LimitReader(f, maxArchiveBytes+1))
	if err != nil {
		return domain.WorkspaceSnapshot{}, fmt.Errorf("read .tapa archive %q: %w", path, err)
	}

	if len(raw) > maxArchiveBytes {
		return domain.WorkspaceSnapshot{}, fmt.Errorf(".tapa archive %q exceeds %d MB limit", path, maxArchiveBytes>>20)
	}

	return s.ImportTapaArchive(ctx, string(raw))
}
