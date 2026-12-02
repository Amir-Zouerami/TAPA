package commands

import _ "embed"

//go:embed content/guide.md
var guideMarkdown string

//go:embed content/typings.d.ts
var typingsDeclarations string

type embeddedContent struct{}

func (embeddedContent) Guide() string   { return guideMarkdown }
func (embeddedContent) Typings() string { return typingsDeclarations }
