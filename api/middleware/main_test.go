package middleware

import (
	"os"
	"testing"

	"github.com/taylorelley/modelhub-server/common/testutil"
)

func TestMain(m *testing.M) {
	os.Exit(testutil.RunWithFixtureCredentials(m))
}
