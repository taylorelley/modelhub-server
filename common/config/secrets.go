package config

import (
	"fmt"
	"strings"
)

// requiredSecret pairs a setting that has no safe default with its environment variable.
type requiredSecret struct {
	env   string
	value func(*Config) string
}

var (
	secretAPIToken      = requiredSecret{"MODELHUB_SERVER_API_TOKEN", func(c *Config) string { return c.APIToken }}
	secretDSN           = requiredSecret{"MODELHUB_DATABASE_DSN", func(c *Config) string { return c.Database.DSN }}
	secretJWT           = requiredSecret{"MODELHUB_JWT_SIGNING_KEY", func(c *Config) string { return c.JWT.SigningKey }}
	secretMasterKey     = requiredSecret{"MODELHUB_CREDENTIAL_MASTER_KEY_BASE64", func(c *Config) string { return c.Credential.MasterKeyBase64 }}
	secretSession       = requiredSecret{"MODELHUB_SERVER_SPACE_SESSION_SECRET_KEY", func(c *Config) string { return c.Space.SessionSecretKey }}
	secretGitalyToken   = requiredSecret{"MODELHUB_SERVER_GITALY_TOKEN", func(c *Config) string { return c.GitalyServer.Token }}
	secretGitalyJWT     = requiredSecret{"MODELHUB_SERVER_GITALY_JWT_SECRET", func(c *Config) string { return c.GitalyServer.JWTSecret }}
	secretGitSignature  = requiredSecret{"MODELHUB_SERVER_GIT_SIGNATURE_SECRET_KEY", func(c *Config) string { return c.Git.SignatureSecertKey }}
	secretResponsesID   = requiredSecret{"MODELHUB_AIGATEWAY_RESPONSES_ID_SECRET", func(c *Config) string { return c.AIGateway.ResponsesIDSecret }}
	secretCasdoorClient = requiredSecret{"MODELHUB_SERVER_CASDOOR_CLIENT_SECRET", func(c *Config) string { return c.Casdoor.ClientSecret }}
)

// serviceSecrets lists, by command path below the root command, the secrets each
// long-running service relies on for authentication, signing or encryption.
var serviceSecrets = map[string][]requiredSecret{
	"start server": {
		secretDSN, secretAPIToken, secretJWT, secretMasterKey, secretGitalyToken, secretGitalyJWT, secretGitSignature,
	},
	"start rproxy":           {secretDSN, secretAPIToken, secretJWT, secretMasterKey, secretSession},
	"aigateway launch":       {secretDSN, secretAPIToken, secretJWT, secretMasterKey, secretSession, secretResponsesID},
	"user launch":            {secretDSN, secretAPIToken, secretJWT, secretMasterKey, secretCasdoorClient},
	"accounting launch":      {secretDSN, secretAPIToken, secretMasterKey},
	"moderation launch":      {secretDSN, secretAPIToken, secretMasterKey},
	"notification launch":    {secretDSN, secretAPIToken, secretMasterKey},
	"dataviewer launch":      {secretDSN, secretAPIToken, secretMasterKey, secretGitalyToken},
	"temporal-worker launch": {secretDSN, secretAPIToken, secretMasterKey, secretGitalyToken},
	"mirror repo-sync":       {secretDSN, secretAPIToken, secretMasterKey, secretGitalyToken},
	"mirror lfs-sync":        {secretDSN, secretAPIToken, secretMasterKey},
	"deploy runner":          {secretAPIToken},
	"deploy logcollector":    {secretAPIToken},
}

// RequiresSecrets reports whether the service has settings that must be set before it starts.
func RequiresSecrets(service string) bool {
	return len(serviceSecrets[service]) > 0
}

// CheckServiceSecrets fails when a secret the service relies on is empty, because an
// empty signing key or token would be accepted silently and authenticate anyone.
func (c *Config) CheckServiceSecrets(service string) error {
	var missing []string
	for _, secret := range serviceSecrets[service] {
		if strings.TrimSpace(secret.value(c)) == "" {
			missing = append(missing, secret.env)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("%s cannot start: set %s", service, strings.Join(missing, ", "))
	}
	return nil
}
