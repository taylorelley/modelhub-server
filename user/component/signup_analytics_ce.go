//go:build !ee && !saas

package component

import "github.com/taylorelley/modelhub-server/builder/store/database"

func (*userComponentImpl) captureSignupSuccess(*database.User) {}
