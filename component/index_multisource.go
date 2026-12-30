//go:build !saas

package component

import "github.com/taylorelley/modelhub-server/common/types"

func indexMultiSource(hfPath, msPath, csgPath string) types.MultiSource {
	return types.MultiSource{
		HFPath:  hfPath,
		MSPath:  msPath,
		CSGPath: csgPath,
	}
}
