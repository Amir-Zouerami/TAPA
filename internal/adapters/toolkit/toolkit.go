// Package toolkit bundles the stateless adapter functions (importers, exporters, code
// generation, load tests) behind the ports the services use.
package toolkit

import (
	"context"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/importers"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/loadtest"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/openapi"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/postgres"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/soap"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/workspaceinit/appdir"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

var (
	_ ports.Interchange  = Interchange{}
	_ ports.HTTPTools    = HTTPTools{}
	_ ports.StorageProbe = StorageProbe{}
)

// Interchange implements ports.Interchange over the importers, OpenAPI and SOAP adapters.
type Interchange struct{}

func (Interchange) ParseCURL(cmd string) (domain.Request, error) { return importers.ParseCURL(cmd) }

func (Interchange) ParseOpenAPI(raw []byte, sourceName string) (domain.Collection, []domain.Folder, []domain.Request, *domain.Environment, error) {
	return openapi.ParseSpec(raw, sourceName)
}

func (Interchange) FetchOpenAPI(ctx context.Context, specURL string) (domain.Collection, []domain.Folder, []domain.Request, *domain.Environment, error) {
	return openapi.FetchSpecFromURL(ctx, specURL)
}

func (Interchange) ParsePostman(raw []byte) (domain.Collection, []domain.Folder, []domain.Request, error) {
	return importers.ParsePostmanV21(raw)
}

func (Interchange) ParseBruno(raw, fileName string) (domain.Request, error) {
	return importers.ParseBruno(raw, fileName)
}

func (Interchange) ParseHAR(raw []byte) (domain.Collection, []domain.Request, error) {
	return importers.ParseHAR(raw)
}

func (Interchange) ParseInsomnia(raw []byte) (domain.Collection, []domain.Folder, []domain.Request, error) {
	return importers.ParseInsomniaV4(raw)
}

func (Interchange) ParseWSDL(raw []byte, sourceName string) (domain.Collection, []domain.Request, *domain.Environment, error) {
	return soap.ParseWSDL(raw, sourceName)
}

func (Interchange) FetchWSDL(ctx context.Context, wsdlURL string) (domain.Collection, []domain.Request, *domain.Environment, error) {
	return soap.FetchWSDL(ctx, wsdlURL)
}

func (Interchange) ParseArchive(raw []byte) (domain.TapaArchive, error) {
	return importers.ParseTapaArchive(raw)
}

func (Interchange) ExportArchive(cols []domain.Collection, folders []domain.Folder, reqs []domain.Request, envs []domain.Environment, examples []domain.RequestExample) (string, error) {
	return importers.ExportTapaArchive(cols, folders, reqs, envs, examples)
}

func (Interchange) ExportPostman(col domain.Collection, folders []domain.Folder, reqs []domain.Request) (string, error) {
	return importers.ExportPostmanV21(col, folders, reqs)
}

func (Interchange) ExportOpenAPI(col domain.Collection, reqs []domain.Request) (string, error) {
	return openapi.ExportCollectionOpenAPI31(col, reqs)
}

func (Interchange) ExportOpenAPIYAML(col domain.Collection, reqs []domain.Request) (string, error) {
	return openapi.ExportCollectionOpenAPI31YAML(col, reqs)
}

func (Interchange) ParseDotEnv(raw string) []domain.KeyValue { return importers.ParseDotEnv(raw) }

func (Interchange) ExportDotEnv(env domain.Environment, includeSecrets bool) string {
	return importers.ExportDotEnv(env, includeSecrets)
}

// HTTPTools implements ports.HTTPTools over the httpx and loadtest adapters.
type HTTPTools struct{}

func (HTTPTools) GenerateCode(target string, req domain.Request, scopes domain.VariableScope) (string, error) {
	return httpx.GenerateCodeSnippet(target, req, scopes)
}

func (HTTPTools) StartOAuth2PKCE(ctx context.Context, p domain.OAuth2PKCEParams) (string, error) {
	return httpx.StartOAuth2PKCE(ctx, httpx.OAuth2PKCERequest{
		AuthURL:      p.AuthURL,
		TokenURL:     p.TokenURL,
		ClientID:     p.ClientID,
		ClientSecret: p.ClientSecret,
		Scopes:       p.Scopes,
	})
}

func (HTTPTools) IntrospectGraphQL(ctx context.Context, exec ports.RequestExecutor, req domain.Request, scopes domain.VariableScope) (domain.GraphQLSchemaSummary, error) {
	return httpx.IntrospectGraphQL(ctx, exec, req, scopes)
}

func (HTTPTools) FilterJSON(rawJSON, queryExpr string) (string, error) {
	return httpx.FilterJSON(rawJSON, queryExpr)
}

func (HTTPTools) PrettyFormatJSON(raw string) (string, error) { return httpx.PrettyFormatJSON(raw) }

func (HTTPTools) ResponseID(res domain.ExecutionResult) string { return httpx.ResponseID(res) }

func (HTTPTools) RunLoadTest(ctx context.Context, exec ports.RequestExecutor, req domain.Request, scopes domain.VariableScope, cfg domain.LoadTestConfig) (domain.LoadTestReport, error) {
	return loadtest.Run(ctx, exec, req, scopes, cfg)
}

func (HTTPTools) RunLoadTestWithProgress(ctx context.Context, exec ports.RequestExecutor, req domain.Request, scopes domain.VariableScope, cfg domain.LoadTestConfig, onProgress func(domain.LoadTestReport)) (domain.LoadTestReport, error) {
	return loadtest.RunWithProgress(ctx, exec, req, scopes, cfg, onProgress)
}

// StorageProbe implements ports.StorageProbe for PostgreSQL.
type StorageProbe struct{}

func (StorageProbe) DataDir() (string, error) { return appdir.Dir() }

func (StorageProbe) TestPostgres(ctx context.Context, dsn string) error {
	return postgres.TestConnection(ctx, dsn)
}
