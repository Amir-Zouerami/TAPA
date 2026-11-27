# Environments & Secrets

TAPA keeps credentials out of plain-text files and separates variables cleanly by scope.

![Environments Editor](images/environments-dark.png)

## Variable Scopes & Precedence

When a request runs, `{{name}}` resolves from lowest to highest precedence:

1. **Global** — shared across environments in the workspace.
2. **Collection** — defined on the parent collection.
3. **Environment** — the currently selected environment.
4. **Local / Data row** — per-iteration values during data-driven collection runs.

## OS Keychain Integration

Marking any variable or auth credential (Bearer token, Basic password, API key, OAuth 2.0 client secret, AWS secret key, BYOB passphrase, PostgreSQL DSN, or HTTP MCP bearer token) as **secret** moves its value straight into the OS keychain:

- SQLite stores only the `•••KEYCHAIN•••` placeholder.
- Keychain entries are scoped per workspace and deleted when the environment or workspace is removed.
- On Linux/macOS/Windows, if the OS keychain is unavailable, TAPA warns you clearly in Settings.

## `.env` Import & Export

- **Import:** Load a `.env` file into an existing or new environment. Existing unmentioned keys and secrets survive; redacted markers (`•••REDACTED•••`, `•••KEYCHAIN•••`) are safely skipped on re-import so real secrets are never overwritten.
- **Export:** Uses the native OS Save dialog (or copy to clipboard).
  - **Include secret values** is **off by default**.
  - When enabled, if any secret cannot be read from the OS keychain, export fails loudly and names the missing secret instead of silently dropping it.

## External Secret Managers

Use a reference directly as a variable value—TAPA resolves it at send time, caches briefly (with `singleflight` deduplication), and never writes the plaintext secret to disk:

| Provider | Syntax | Authentication |
| --- | --- | --- |
| **HashiCorp Vault** | `vault://secret/app/db#password` | `VAULT_ADDR`, `VAULT_TOKEN` (or `~/.vault-token`), optional `VAULT_NAMESPACE` |
| **1Password CLI** | `op://Vault/Item/field` | Signed-in `op` CLI |
| **AWS Secrets Manager** | `awssm://prod/db#password` | Standard AWS credential chain |

Clear the in-memory external secret cache anytime from **Settings → Security** after rotating a secret.
