package errorx

const errSandboxPrefix = "SANDBOX-ERR"

// Error code enumeration
const (
	codeSandboxNameEmptyErr           = iota // name is empty
	codeSandboxNameTooLongErr                // name exceeds maximum length
	codeSandboxNameUppercaseErr              // contains uppercase letters
	codeSandboxNameInvalidCharErr            // contains invalid characters or format error
	codeSandboxCrossClusterRestartErr        // restart targets a different cluster
)

var (
	// Description: Sandbox name is empty.
	//
	// en-US: Sandbox name is empty.
	ErrSandboxNameEmpty error = CustomError{prefix: errSandboxPrefix, code: codeSandboxNameEmptyErr}

	// Description: Sandbox name exceeds maximum length (253 characters).
	//
	// en-US: Sandbox name exceeds maximum length (253 characters).
	ErrSandboxNameTooLong error = CustomError{prefix: errSandboxPrefix, code: codeSandboxNameTooLongErr}

	// Description: Sandbox name contains uppercase letters (only lowercase allowed).
	//
	// en-US: Sandbox name contains uppercase letters (only lowercase allowed).
	ErrSandboxNameUppercase error = CustomError{prefix: errSandboxPrefix, code: codeSandboxNameUppercaseErr}

	// Description: Sandbox name has invalid characters or format (only a-z, 0-9, -, . allowed; cannot start/end with -/. or have consecutive -/. ).
	//
	// en-US: Sandbox name has invalid characters or format (only a-z, 0-9, -, . allowed; cannot start/end with -/. or have consecutive -/. ).
	ErrSandboxNameInvalidChar error = CustomError{prefix: errSandboxPrefix, code: codeSandboxNameInvalidCharErr}

	// Description: A sandbox cannot be restarted onto a resource in a different cluster because its persistent data is cluster-scoped.
	//
	// en-US: A sandbox cannot be restarted onto a resource in a different cluster because its persistent data is cluster-scoped.
	ErrSandboxCrossClusterRestart error = CustomError{prefix: errSandboxPrefix, code: codeSandboxCrossClusterRestartErr}
)
