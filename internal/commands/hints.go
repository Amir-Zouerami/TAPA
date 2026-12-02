package commands

import "github.com/Amir-Zouerami/TAPA/internal/domain"

type toolHints struct {
	readOnly    bool
	destructive bool
	idempotent  bool
}

// explicitHints assigns MCP annotations explicitly per command rather than guessing from names.
// Execute commands are marked destructive because they can mutate remote state.
var explicitHints = map[string]toolHints{
	"workspaces_list":            {readOnly: true, idempotent: true},
	"workspaces_create":          {destructive: false, idempotent: false},
	"workspaces_update":          {destructive: false, idempotent: true},
	"workspaces_delete":          {destructive: true, idempotent: true},
	"collections_list":           {readOnly: true, idempotent: true},
	"collections_get":            {readOnly: true, idempotent: true},
	"collections_create":         {destructive: false, idempotent: false},
	"collections_update":         {destructive: false, idempotent: true},
	"collections_duplicate":      {destructive: false, idempotent: false},
	"collections_delete":         {destructive: true, idempotent: true},
	"collections_run":            {destructive: true, idempotent: false},
	"loadtest_run":               {destructive: true, idempotent: false},
	"loadtest_reports_list":      {readOnly: true, idempotent: true},
	"loadtest_reports_get":       {readOnly: true, idempotent: true},
	"loadtest_reports_save":      {destructive: false, idempotent: true},
	"loadtest_reports_delete":    {destructive: true, idempotent: true},
	"folders_list":               {readOnly: true, idempotent: true},
	"folders_get":                {readOnly: true, idempotent: true},
	"folders_create":             {destructive: false, idempotent: false},
	"folders_update":             {destructive: false, idempotent: true},
	"folders_delete":             {destructive: true, idempotent: true},
	"requests_list":              {readOnly: true, idempotent: true},
	"requests_get":               {readOnly: true, idempotent: true},
	"requests_create":            {destructive: false, idempotent: false},
	"requests_update":            {destructive: false, idempotent: true},
	"requests_duplicate":         {destructive: false, idempotent: false},
	"requests_delete":            {destructive: true, idempotent: true},
	"requests_execute":           {destructive: true, idempotent: false},
	"requests_send":              {destructive: true, idempotent: false},
	"examples_list":              {readOnly: true, idempotent: true},
	"examples_save":              {destructive: false, idempotent: true},
	"examples_delete":            {destructive: true, idempotent: true},
	"environments_list":          {readOnly: true, idempotent: true},
	"environments_get":           {readOnly: true, idempotent: true},
	"environments_create":        {destructive: false, idempotent: false},
	"environments_update":        {destructive: false, idempotent: true},
	"environments_delete":        {destructive: true, idempotent: true},
	"environments_set_variable":  {destructive: false, idempotent: true},
	"environments_export":        {readOnly: true, idempotent: true},
	"environments_reveal_secret": {readOnly: true, idempotent: true},
	"history_list":               {readOnly: true, idempotent: true},
	"history_get":                {readOnly: true, idempotent: true},
	"history_toggle_pin":         {destructive: false, idempotent: false},
	"history_clear":              {destructive: true, idempotent: true},
	"import_collection":          {destructive: false, idempotent: false},
	"settings_get":               {readOnly: true, idempotent: true},
	"settings_update":            {destructive: false, idempotent: true},
	"guide_get":                  {readOnly: true, idempotent: true},
	"typings_get":                {readOnly: true, idempotent: true},
}

func applyExplicitHints(c *Command) {
	if h, ok := explicitHints[c.Name]; ok {
		c.ReadOnly = h.readOnly
		c.Destructive = h.destructive
		c.Idempotent = h.idempotent
		return
	}

	c.ReadOnly = c.Scope == domain.AgentScopeRead
	c.Destructive = c.Scope != domain.AgentScopeRead
}
