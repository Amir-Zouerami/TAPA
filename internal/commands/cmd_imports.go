package commands

import (
	"context"
	"strings"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
)

type importCollectionInput struct {
	workspaceArg
	Format     string `json:"format" jsonschema:"One of: openapi, postman, har, insomnia"`
	Content    string `json:"content" jsonschema:"Raw spec or collection JSON/YAML text"`
	SourceName string `json:"sourceName,omitempty" jsonschema:"Optional display name for OpenAPI imports"`
}

func importCommands() []Command {
	return []Command{
		Define("import_collection",
			"Import a Postman v2.1, OpenAPI, HAR, or Insomnia collection from raw text.",
			`{"format":"openapi","content":"openapi: 3.1.0\n..."}`, domain.AgentScopeEdit,
			func(ctx context.Context, r *Registry, _ CallContext, in importCollectionInput) (domain.Collection, error) {
				if strings.TrimSpace(in.Content) == "" {
					return domain.Collection{}, usageErrorf("content is required")
				}

				var (
					col domain.Collection
					err error
				)
				switch strings.ToLower(strings.TrimSpace(in.Format)) {
				case "openapi":
					col, err = r.svc.ImportOpenAPIFile(ctx, in.Content, in.SourceName)
				case "postman":
					col, err = r.svc.ImportPostmanV21(ctx, in.Content)
				case "har":
					col, err = r.svc.ImportHARFile(ctx, in.Content)
				case "insomnia":
					col, err = r.svc.ImportInsomniaV4(ctx, in.Content)
				default:
					return domain.Collection{}, usageErrorf("unsupported format %q; use openapi, postman, har, or insomnia", in.Format)
				}

				if err != nil {
					return domain.Collection{}, err
				}

				return redact.ScrubCollection(col), nil
			},
		),
	}
}
