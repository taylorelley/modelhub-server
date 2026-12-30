package git

import (
	"github.com/taylorelley/modelhub-server/builder/git/gitserver"
	"github.com/taylorelley/modelhub-server/builder/git/gitserver/gitaly"
	"github.com/taylorelley/modelhub-server/common/config"
)

func NewGitServer(config *config.Config) (gitserver.GitServer, error) {
	gitServer, err := gitaly.NewClient(config)
	return gitServer, err
}
