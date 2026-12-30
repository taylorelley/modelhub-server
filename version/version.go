package version

var (
	// GitRevision is the commit hash of the repo.
	// Injected during build.
	GitRevision = "0000000"

	//ModelhubAPIVersion is the version of ModelhubAPI.
	// Injected during build.
	ModelhubAPIVersion = "v1.0"
)
