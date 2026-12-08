package main

import (
	"flag"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseInterspersed_FlagsAfterPositionals(t *testing.T) {
	fs := flag.NewFlagSet("send", flag.ContinueOnError)
	env := fs.String("env", "", "")
	asJSON := fs.Bool("json", false, "")
	pos, err := parseInterspersed(fs, []string{"GET", "http://x", "--env", "prod", "--json"})
	require.NoError(t, err)
	assert.Equal(t, []string{"GET", "http://x"}, pos)
	assert.Equal(t, "prod", *env)
	assert.True(t, *asJSON)
}
