package sensitive

import (
	"github.com/taylorelley/modelhub-server/builder/sensitive/internal"
	"github.com/taylorelley/modelhub-server/common/config"
)

func LoadFromDB() internal.Loader {
	return internal.FromDatabase()
}

func LoadFromConfig(cfg *config.Config) internal.Loader {
	return internal.NewConfigLoader(cfg)
}
