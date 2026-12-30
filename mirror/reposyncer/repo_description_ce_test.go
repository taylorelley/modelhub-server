//go:build !saas

package reposyncer

import (
	"testing"

	mockgit "github.com/taylorelley/modelhub-server/_mocks/github.com/taylorelley/modelhub-server/builder/git/gitserver"
	mockdb "github.com/taylorelley/modelhub-server/_mocks/github.com/taylorelley/modelhub-server/builder/store/database"
	"github.com/taylorelley/modelhub-server/common/types"
)

func expectDescriptionGeneration(
	t *testing.T,
	mockGit *mockgit.MockGitServer,
	mockRepoStore *mockdb.MockRepoStore,
	mockPromptPrefixStore *mockdb.MockPromptPrefixStore,
	mockLLMConfigStore *mockdb.MockLLMConfigStore,
	repoType types.RepositoryType,
	namespace, name, ref string,
	descriptionErr error,
) {
}
