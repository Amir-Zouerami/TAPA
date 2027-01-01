# Environments & Secrets

TAPA keeps credentials out of plain-text files and separates variables cleanly by scope.

![Environments Editor](images/environments-dark.png)

On the **Variables** page, collections are listed on the left. With more than eight collections a **Filter collections** box appears above the list.

## Variable Scopes & Precedence

Every variable lives on one page, **Environments**, with three kinds in the list on the left. Each one says in a sentence what it is and which value wins:

- **Globals** — available to every request, whichever environment is selected. They always exist (TAPA creates them the first time you save one). Lowest priority.
- **Environments** — one per server you call (Local, Staging, Production). Only the one selected in the top bar is used, and its values win over the other two.
- **Collections** — variables and shared headers every request of one collection uses. Open a collection's **⋯ → Variables & shared headers…** to jump straight to it.

When a request runs, `{{name}}` resolves from lowest to highest precedence:

1. **Global**
2. **Collection**
3. **Environment**
4. **Local / Data row** — per-iteration values during data-driven collection runs.

Click a `{{variable}}` in the address bar to change its value in place and choose where it is saved: the environment, the collection or the Globals.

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
