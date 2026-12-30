package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestCheckServiceSecrets verifies that a service names every missing secret and starts once they are set.
func TestCheckServiceSecrets(t *testing.T) {
	cfg := &Config{}
	require.True(t, RequiresSecrets("start rproxy"))
	require.False(t, RequiresSecrets("version"))
	require.NoError(t, cfg.CheckServiceSecrets("version"))

	cfg.Database.DSN = "postgresql://localhost/db"
	cfg.APIToken = "token"
	cfg.Credential.MasterKeyBase64 = " "
	err := cfg.CheckServiceSecrets("start rproxy")
	require.EqualError(t, err, "start rproxy cannot start: set MODELHUB_JWT_SIGNING_KEY, MODELHUB_CREDENTIAL_MASTER_KEY_BASE64, MODELHUB_SERVER_SPACE_SESSION_SECRET_KEY")

	cfg.JWT.SigningKey = "jwt"
	cfg.Credential.MasterKeyBase64 = "key"
	cfg.Space.SessionSecretKey = "session"
	require.NoError(t, cfg.CheckServiceSecrets("start rproxy"))
}
