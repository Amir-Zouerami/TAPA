package httpx

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

// graphQLIntrospectionQuery is the standard introspection query. The TypeRef fragment nests
// ofType seven levels deep, enough for any realistic wrapper chain such as [[Int!]!]!.
const graphQLIntrospectionQuery = `query TapaIntrospectionQuery {
  __schema {
    queryType { name }
    mutationType { name }
    subscriptionType { name }
    types {
      kind
      name
      description
      fields(includeDeprecated: true) {
        name
        description
        args { ...InputValue }
        type { ...TypeRef }
      }
      inputFields { ...InputValue }
      interfaces { ...TypeRef }
      enumValues(includeDeprecated: true) { name }
      possibleTypes { ...TypeRef }
    }
  }
}

fragment InputValue on __InputValue {
  name
  description
  type { ...TypeRef }
  defaultValue
}

fragment TypeRef on __Type {
  kind
  name
  ofType {
    kind name
    ofType {
      kind name
      ofType {
        kind name
        ofType {
          kind name
          ofType {
            kind name
            ofType {
              kind name
              ofType { kind name }
            }
          }
        }
      }
    }
  }
}`

// GraphQL summary types live in domain so services can return them.
type (
	GraphQLFieldSummary  = domain.GraphQLFieldSummary
	GraphQLTypeSummary   = domain.GraphQLTypeSummary
	GraphQLSchemaSummary = domain.GraphQLSchemaSummary
)

// IntrospectGraphQL executes the standard GraphQL __schema introspection query
// using the configured request/auth/TLS transport and returns a clean UI summary.
func IntrospectGraphQL(
	ctx context.Context,
	exec ports.RequestExecutor,
	req domain.Request,
	scopes domain.VariableScope,
) (GraphQLSchemaSummary, error) {
	introReq := req
	introReq.Method = domain.MethodPOST
	introReq.BodyFormat = domain.BodyGraphQL
	introReq.GraphQL = domain.GraphQLBody{
		Query:     graphQLIntrospectionQuery,
		Variables: "{}",
	}

	res, err := exec.Execute(ctx, introReq, scopes)
	if err != nil {
		return GraphQLSchemaSummary{}, err
	}

	if res.StatusCode >= 400 {
		return GraphQLSchemaSummary{}, fmt.Errorf("introspection returned HTTP %d", res.StatusCode)
	}

	body, err := introspectionBody(exec, res)
	if err != nil {
		return GraphQLSchemaSummary{}, err
	}

	var payload rawIntrospection
	if err := json.Unmarshal(body, &payload); err != nil {
		return GraphQLSchemaSummary{}, fmt.Errorf("invalid introspection JSON: %w", err)
	}

	if len(payload.Errors) > 0 {
		return GraphQLSchemaSummary{}, fmt.Errorf("graphql error: %s", payload.Errors[0].Message)
	}

	return summarizeSchema(payload), nil
}

// fullBodyProvider is implemented by executors that keep the complete body of truncated responses.
type fullBodyProvider interface {
	FullBody(id string) (string, bool)
}

// introspectionBody returns the complete response body. Large schemas exceed the inline cap, so
// the full body is fetched from the executor's cache instead of the truncated copy.
func introspectionBody(exec ports.RequestExecutor, res domain.ExecutionResult) ([]byte, error) {
	if !res.BodyTruncated {
		return []byte(res.Body), nil
	}

	if p, ok := exec.(fullBodyProvider); ok {
		if full, found := p.FullBody(ResponseID(res)); found {
			return []byte(full), nil
		}
	}

	return nil, fmt.Errorf("introspection response is too large to read (%d bytes); the server may be streaming it or the executor does not retain large bodies", res.SizeBytes)
}

type rawTypeRef struct {
	Kind   string      `json:"kind"`
	Name   string      `json:"name"`
	OfType *rawTypeRef `json:"ofType"`
}

type rawInputValue struct {
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Type        rawTypeRef `json:"type"`
}

type rawField struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Args        []rawInputValue `json:"args"`
	Type        rawTypeRef      `json:"type"`
}

type rawType struct {
	Kind        string          `json:"kind"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Fields      []rawField      `json:"fields"`
	InputFields []rawInputValue `json:"inputFields"`
	EnumValues  []struct {
		Name string `json:"name"`
	} `json:"enumValues"`
	PossibleTypes []rawTypeRef `json:"possibleTypes"`
}

type rawRootType struct {
	Name string `json:"name"`
}

type rawIntrospection struct {
	Data struct {
		Schema struct {
			QueryType        *rawRootType `json:"queryType"`
			MutationType     *rawRootType `json:"mutationType"`
			SubscriptionType *rawRootType `json:"subscriptionType"`
			Types            []rawType    `json:"types"`
		} `json:"__schema"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

// formatTypeRef renders a type reference the way SDL writes it, e.g. [Int!]!.
func formatTypeRef(r *rawTypeRef) string {
	if r == nil {
		return "Unknown"
	}

	switch r.Kind {
	case "NON_NULL":
		return formatTypeRef(r.OfType) + "!"
	case "LIST":
		return "[" + formatTypeRef(r.OfType) + "]"
	default:
		if r.Name != "" {
			return r.Name
		}

		return formatTypeRef(r.OfType)
	}
}

func summarizeInputValues(values []rawInputValue) []GraphQLFieldSummary {
	out := make([]GraphQLFieldSummary, 0, len(values))
	for _, v := range values {
		out = append(out, GraphQLFieldSummary{
			Name:        v.Name,
			Description: v.Description,
			Args:        []string{},
			TypeName:    formatTypeRef(&v.Type),
		})
	}

	return out
}

func summarizeSchema(payload rawIntrospection) GraphQLSchemaSummary {
	schema := payload.Data.Schema
	out := GraphQLSchemaSummary{Types: make([]GraphQLTypeSummary, 0, len(schema.Types))}

	if schema.QueryType != nil {
		out.QueryType = schema.QueryType.Name
	}

	if schema.MutationType != nil {
		out.MutationType = schema.MutationType.Name
	}

	if schema.SubscriptionType != nil {
		out.SubscriptionType = schema.SubscriptionType.Name
	}

	for _, t := range schema.Types {
		if strings.HasPrefix(t.Name, "__") {
			continue
		}

		summary := GraphQLTypeSummary{
			Name:        t.Name,
			Kind:        t.Kind,
			Description: t.Description,
			Fields:      make([]GraphQLFieldSummary, 0, len(t.Fields)),
			InputFields: summarizeInputValues(t.InputFields),
		}

		for _, f := range t.Fields {
			args := make([]string, 0, len(f.Args))
			for _, a := range f.Args {
				args = append(args, fmt.Sprintf("%s: %s", a.Name, formatTypeRef(&a.Type)))
			}

			summary.Fields = append(summary.Fields, GraphQLFieldSummary{
				Name:        f.Name,
				Description: f.Description,
				Args:        args,
				TypeName:    formatTypeRef(&f.Type),
			})
		}

		for _, ev := range t.EnumValues {
			summary.EnumValues = append(summary.EnumValues, ev.Name)
		}

		for _, pt := range t.PossibleTypes {
			summary.PossibleTypes = append(summary.PossibleTypes, formatTypeRef(&pt))
		}

		if len(summary.InputFields) == 0 {
			summary.InputFields = nil
		}

		out.Types = append(out.Types, summary)
	}

	return out
}
