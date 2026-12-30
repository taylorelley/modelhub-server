package testutil

import (
	"os"
	"testing"
)

// RunWithFixtureCredentials runs a package's tests with the fixture master key
// set, for packages whose tests open a store. The storage keys are derived once
// per process and have no default, so the key must be set before the first test.
func RunWithFixtureCredentials(m *testing.M) int {
	const variable = "MODELHUB_CREDENTIAL_MASTER_KEY_BASE64"
	if os.Getenv(variable) == "" {
		if err := os.Setenv(variable, SQLFixtureCredentialMasterKey); err != nil {
			panic(err)
		}
	}
	return m.Run()
}
