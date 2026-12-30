package errorx

import "fmt"

const errRunnerPrefix = "RUNNER-ERR"
const (
	codeRunnerMaxRevisionErr = iota
	codeRunnerGetMaxScaleFailedErr
	codeRunnerDuplicateRevisionErr
	codeRevisionNotReadyErr
	codeTrafficPercentNotZeroErr
)

var RunnerErrors = map[string]error{
	fmt.Sprintf("%s-%d", errRunnerPrefix, codeRunnerMaxRevisionErr):       ErrRunnerMaxRevision,
	fmt.Sprintf("%s-%d", errRunnerPrefix, codeRunnerGetMaxScaleFailedErr): ErrRunnerGetMaxScaleFailed,
	fmt.Sprintf("%s-%d", errRunnerPrefix, codeRunnerDuplicateRevisionErr): ErrRunnerDuplicateRevision,
	fmt.Sprintf("%s-%d", errServerlessPrefix, codeInvalidPercentErr):      ErrInvalidPercent,
	fmt.Sprintf("%s-%d", errServerlessPrefix, codeRevisionNotFoundErr):    ErrRevisionNotFound,
	fmt.Sprintf("%s-%d", errRunnerPrefix, codeRevisionNotReadyErr):        ErrRevisionNotReady,
	fmt.Sprintf("%s-%d", errRunnerPrefix, codeTrafficPercentNotZeroErr):   ErrTrafficPercentNotZero,
}

var (
	// Description: The max revision number exceeds the max replica number.
	//
	// en-US: The max revision number exceeds the max replica number.
	ErrRunnerMaxRevision error = CustomError{prefix: errRunnerPrefix, code: codeRunnerMaxRevisionErr}

	// Description: Failed to get max scale.
	//
	// en-US: Failed to get max scale.
	ErrRunnerGetMaxScaleFailed error = CustomError{prefix: errRunnerPrefix, code: codeRunnerGetMaxScaleFailedErr}

	// Description: The revision with commit already exists.
	//
	// en-US: The revision with commit already exists.
	ErrRunnerDuplicateRevision error = CustomError{prefix: errRunnerPrefix, code: codeRunnerDuplicateRevisionErr}

	// Description: The revision is not ready.
	//
	// en-US: The revision is not ready.
	ErrRevisionNotReady error = CustomError{prefix: errRunnerPrefix, code: codeRevisionNotReadyErr}

	// Description: The traffic percent is not zero.
	//
	// en-US: The traffic percent is not zero.
	ErrTrafficPercentNotZero error = CustomError{prefix: errRunnerPrefix, code: codeTrafficPercentNotZeroErr}
)
