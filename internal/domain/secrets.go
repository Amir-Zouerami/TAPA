package domain

// RedactedPlaceholder replaces a secret value that was deliberately stripped from an export,
// sync bundle, or other artifact leaving the local machine.
const RedactedPlaceholder = "***REDACTED***"

// SecretField is a named, writable view of one credential-bearing string inside a larger struct.
type SecretField struct {
	Name  string
	Value *string
}

// SecretFields lists every credential-bearing field of the auth config. The slice points into the
// receiver, so callers can read and rewrite the values in place. Scrubbing, merging and keychain
// externalization all share this one list, so a new scheme only has to be registered here.
func (a *AuthConfig) SecretFields() []SecretField {
	return []SecretField{
		{Name: "bearerToken", Value: &a.BearerToken},
		{Name: "basicPassword", Value: &a.BasicPassword},
		{Name: "apiKeyValue", Value: &a.APIKeyValue},
		{Name: "oauth2Secret", Value: &a.OAuth2Secret},
		{Name: "oauth2Token", Value: &a.OAuth2Token},
		{Name: "digestPassword", Value: &a.DigestPassword},
		{Name: "awsSecretKey", Value: &a.AWSSecretKey},
		{Name: "awsSessionToken", Value: &a.AWSSessionToken},
	}
}
