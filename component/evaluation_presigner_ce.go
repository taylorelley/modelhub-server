//go:build !ee && !saas

package component

import "github.com/taylorelley/modelhub-server/common/config"

// initPresigner returns nil in CE build (no StorageGatewayComponent available).
func initPresigner(config *config.Config) presignURLer {
	return nil
}
