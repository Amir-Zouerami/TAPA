package domain

import "testing"

func FuzzTemplatesAndDeepLinks(f *testing.F) {
	f.Add("{{a}} {{ b }} {{{c}}} {{$uuid}} {{", "tapa://send?method=POST&url=http://x")
	f.Add("{{}}{{ }}}}{{{{x}}}}", "tapa://request/")
	f.Add("{{$randomInt}}", "tapa://schematica/a")

	scopes := VariableScope{Global: map[string]string{"a": "1"}, Environment: map[string]string{"b": "{{a}}"}}

	f.Fuzz(func(_ *testing.T, tmpl, uri string) {
		_, _ = ResolveTemplate(tmpl, scopes)
		_ = InspectTemplateVariables(tmpl, scopes)
		_, _ = ParseDeepLink(uri)
	})
}
