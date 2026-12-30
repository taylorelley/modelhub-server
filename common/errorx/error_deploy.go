package errorx

const errDeployPrefix = "DEPLOY-ERR"

const (
	codeDeployNameAlreadyExistsErr = iota
	codeDeployStopFirstErr
)

var (
	// Description: A deploy with the same name already exists for this deploy type.
	//
	// en-US: Deploy name already exists for this deploy type.
	ErrDeployNameAlreadyExists error = CustomError{prefix: errDeployPrefix, code: codeDeployNameAlreadyExistsErr}

	// Description: The deploy is still running, please stop it first before updating.
	//
	// en-US: The deploy is still running, please stop it first before updating.
	ErrDeployStopFirst error = CustomError{prefix: errDeployPrefix, code: codeDeployStopFirstErr}
)
