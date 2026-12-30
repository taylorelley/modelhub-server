package errorx

const errPDConfigPrefix = "PD-ERR"

const (
	codePDConfigInvalid = iota
)

var (
	// The PD (Prefill-Decode) disaggregation configuration is invalid.
	//
	// Description: The PD disaggregation configuration provided in the request is invalid. This includes missing PD config, missing prefill or decode role, invalid TP/DP/EP/PodsSize values, or GPU count mismatch.
	//
	// en-US: Invalid PD disaggregation configuration
	ErrPDConfigInvalid error = CustomError{prefix: errPDConfigPrefix, code: codePDConfigInvalid}
)

func PDConfigInvalid(originErr error, ext context) error {
	return CustomError{
		prefix:  errPDConfigPrefix,
		code:    codePDConfigInvalid,
		err:     originErr,
		context: ext,
	}
}
