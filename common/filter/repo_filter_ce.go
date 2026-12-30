//go:build !ee && !saas

package filter

import "github.com/taylorelley/modelhub-server/common/config"

func NewRepoFilter(_ *config.Config) RepoFilter {
	return nil
}
