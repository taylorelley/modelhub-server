package middleware

import (
	"os"
	"testing"

	"opencsg.com/csghub-server/common/testutil"
)

func TestMain(m *testing.M) {
	os.Exit(testutil.RunWithFixtureCredentials(m))
}
