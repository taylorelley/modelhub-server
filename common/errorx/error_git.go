package errorx

const errGitPrefix = "GIT-ERR"

const (
	gitCloneFailed = iota
	gitPullFailed
	gitPushFailed
	// git commit related errors
	gitCommitFailed
	gitFindCommitFailed
	gitCountCommitsFailed
	gitCommitNotFound
	// git diff related errors
	gitDiffFailed
	gitAuthFailed
	gitRepoNotFound
	// git branch related errors
	gitFindBranchFailed
	gitBranchNotFound
	gitDeleteBranchFailed
	gitCreateBranchFailed
	gitSetDefaultBranchFailed
	gitFileNotFound
	gitUploadFailed
	gitDownloadFailed
	gitConnectionFailed
	gitLfsError
	fileTooLarge
	gitGetTreeEntryFailed
	gitCommitFilesFailed
	gitGetBlobsFailed
	gitGetLfsPointersFailed
	gitListLastCommitsForTreeFailed
	gitGetBlobInfoFailed
	gitListFilesFailed
	gitCreateMirrorFailed
	gitMirrorSyncFailed
	gitCheckRepositoryExistsFailed
	gitCreateRepositoryFailed
	gitDeleteRepositoryFailed
	gitGetRepositoryFailed
	gitServiceUnavaliable
	gitCopyRepositoryFailed
	gitReplicateRepositoryFailed
	gitUsingGitInXnetRepository
	gitGetRepositorySizeFailed
	gitCreateForkFailed
	gitGetArchiveFailed
	gitInvalidURL
)

var (
	// --- GIT-ERR-xxx: Git/Upload, Download, Resource Synchronization ---
	// git clone operation failed
	//
	// Description: The attempt to clone a remote Git repository to the local system failed. This could be due to network issues, incorrect repository URL, or insufficient permissions.
	//
	// en-US: Failed to clone repository
	ErrGitCloneFailed error = CustomError{prefix: errGitPrefix, code: gitCloneFailed}
	// git pull operation failed
	//
	// Description: Failed to fetch from and integrate with another repository or a local branch. This can be caused by merge conflicts, network problems, or authentication issues.
	//
	// en-US: Failed to pull changes from repository
	ErrGitPullFailed error = CustomError{prefix: errGitPrefix, code: gitPullFailed}
	// git push operation failed
	//
	// Description: Failed to update remote refs along with associated objects. This might happen if the remote branch has new commits, or due to insufficient push permissions.
	//
	// en-US: Failed to push changes to repository
	ErrGitPushFailed error = CustomError{prefix: errGitPrefix, code: gitPushFailed}
	// git commit operation failed
	//
	// Description: The attempt to record changes to the repository failed. This could be due to an empty staging area, a pre-commit hook failure, or incorrect user configuration.
	//
	// en-US: Failed to commit changes
	ErrGitCommitFailed error = CustomError{prefix: errGitPrefix, code: gitCommitFailed}
	// failed to find a specific git commit
	//
	// Description: An error occurred while searching for a specific commit. The commit hash may be malformed or the search operation itself failed.
	//
	// en-US: Failed to find commit
	ErrGitFindCommitFailed error = CustomError{prefix: errGitPrefix, code: gitFindCommitFailed}
	// failed to count git commits
	//
	// Description: An error occurred while trying to count the number of commits in a branch or repository.
	//
	// en-US: Failed to count commits
	ErrGitCountCommitsFailed error = CustomError{prefix: errGitPrefix, code: gitCountCommitsFailed}
	// the specified git commit does not exist
	//
	// Description: The commit referenced by the provided hash or reference could not be found in the repository's history.
	//
	// en-US: Commit not found
	ErrGitCommitNotFound error = CustomError{prefix: errGitPrefix, code: gitCommitNotFound}
	// git diff operation failed
	//
	// Description: An error occurred while generating a diff between two commits, branches, or files.
	//
	// en-US: Failed to generate diff
	ErrGitDiffFailed error = CustomError{prefix: errGitPrefix, code: gitDiffFailed}
	// git authentication failed
	//
	// Description: Authentication with the remote Git server failed. Please check your credentials (e.g., token, SSH key) and permissions.
	//
	// en-US: Git authentication failed
	ErrGitAuthFailed error = CustomError{prefix: errGitPrefix, code: gitAuthFailed}
	// git repository not found
	//
	// Description: The specified remote Git repository could not be found. Please verify the URL and ensure the repository exists and is accessible.
	//
	// en-US: Repository not found
	ErrGitRepoNotFound error = CustomError{prefix: errGitPrefix, code: gitRepoNotFound}
	// failed to find a specific git branch
	//
	// Description: An error occurred while searching for a specific branch. The branch name may be malformed or the search operation itself failed.
	//
	// en-US: Failed to find branch
	ErrGitFindBranchFailed error = CustomError{prefix: errGitPrefix, code: gitFindBranchFailed}
	// the specified git branch does not exist
	//
	// Description: The specified branch name could not be found in the repository.
	//
	// en-US: Branch not found
	ErrGitBranchNotFound error = CustomError{prefix: errGitPrefix, code: gitBranchNotFound}
	// failed to delete a git branch
	//
	// Description: The attempt to delete a local or remote branch failed. This may be due to insufficient permissions or because the branch is protected.
	//
	// en-US: Failed to delete branch
	ErrGitDeleteBranchFailed error = CustomError{prefix: errGitPrefix, code: gitDeleteBranchFailed}
	// file not found in the git repository at the specified path or commit
	//
	// Description: The requested file could not be found at the specified path within the given branch or commit of the Git repository.
	//
	// en-US: File not found in repository
	ErrGitFileNotFound error = CustomError{prefix: errGitPrefix, code: gitFileNotFound}
	// file upload to the git repository failed
	//
	// Description: An error occurred while attempting to upload a file to the Git repository.
	//
	// en-US: File upload failed
	ErrGitUploadFailed error = CustomError{prefix: errGitPrefix, code: gitUploadFailed}
	// file download from the git repository failed
	//
	// Description: An error occurred while attempting to download a file from the Git repository. Check file path, permissions, and network connectivity.
	//
	// en-US: File download failed
	ErrGitDownloadFailed error = CustomError{prefix: errGitPrefix, code: gitDownloadFailed}
	// failed to connect to the git remote server
	//
	// Description: A connection to the remote Git server could not be established. Please check your network connection, firewall settings, and the remote server's status.
	//
	// en-US: Failed to connect to Git server
	ErrGitConnectionFailed error = CustomError{prefix: errGitPrefix, code: gitConnectionFailed}
	// an error occurred with git-lfs
	//
	// Description: An unspecified error occurred during a Git LFS (Large File Storage) operation. Check LFS configuration and logs for more details.
	//
	// en-US: Git LFS operation failed
	ErrGitLfsError error = CustomError{prefix: errGitPrefix, code: gitLfsError}
	// the file is too large to be processed or uploaded
	//
	// Description: The file exceeds the configured maximum size limit for this operation. Consider using Git LFS for large files.
	//
	// en-US: File is too large
	ErrFileTooLarge error = CustomError{prefix: errGitPrefix, code: fileTooLarge} // Custom error for file size limit exceeded
	// the git service is currently unavailable
	//
	// Description: The Git hosting service is temporarily unavailable or unreachable. Please try again later.
	//
	// en-US: Git service is unavailable
	ErrServiceUnavaliable error = CustomError{prefix: errGitPrefix, code: gitServiceUnavaliable}

	// get git tree entry failed
	//
	// Description: Get git tree entry failed. This can be caused by network problems, authentication issues, or the specified tree entry does not exist.
	//
	// en-US: Get git tree entry failed
	ErrGetTreeEntryFailed error = CustomError{prefix: errGitPrefix, code: gitGetTreeEntryFailed}

	// commit git files failed
	//
	// Description: Commit git files failed. This can be caused by network problems, authentication issues, or the specified files do not exist.
	//
	// en-US: Commit git files failed
	ErrCommitFilesFailed error = CustomError{prefix: errGitPrefix, code: gitCommitFilesFailed}
	// get git blobs failed
	//
	// Description: Get git blobs failed. This can be caused by network problems, authentication issues, or the specified blobs do not exist.
	//
	// en-US: Get git blobs failed
	ErrGetBlobsFailed error = CustomError{prefix: errGitPrefix, code: gitGetBlobsFailed}
	// get git lfs pointers failed
	//
	// Description: Get git lfs pointers failed. This can be caused by network problems, authentication issues, or the specified lfs pointers do not exist.
	//
	// en-US: Get git lfs pointers failed
	ErrGetLfsPointersFailed error = CustomError{prefix: errGitPrefix, code: gitGetLfsPointersFailed}
	// get git tree last commit failed
	//
	// Description: Get git tree last commit failed. This can be caused by network problems, authentication issues, or the specified tree does not exist.
	//
	// en-US: Get git tree last commit failed
	ErrListLastCommitsForTreeFailed error = CustomError{prefix: errGitPrefix, code: gitListLastCommitsForTreeFailed}
	// get git blob info failed
	//
	// Description: Get git blob info failed. This can be caused by network problems, authentication issues, or the specified blob does not exist.
	//
	// en-US: Get git blob info failed
	ErrGetBlobInfoFailed error = CustomError{prefix: errGitPrefix, code: gitGetBlobInfoFailed}
	// get git files failed
	//
	// Description: Get git files failed. This can be caused by network problems, authentication issues, or the specified files do not exist.
	//
	// en-US: Get git files failed
	ErrListFilesFailed error = CustomError{prefix: errGitPrefix, code: gitListFilesFailed}
	// create mirror failed
	//
	// Description: Create mirror failed. This can be caused by network problems, authentication issues, or the specified repository does not exist.
	//
	// en-US: Create mirror failed
	ErrCreateMirrorFailed error = CustomError{prefix: errGitPrefix, code: gitCreateMirrorFailed}
	// sync mirror failed
	//
	// Description: Sync mirror failed. This can be caused by network problems, authentication issues, or the specified repository does not exist.
	//
	// en-US: Sync mirror failed
	ErrMirrorSyncFailed error = CustomError{prefix: errGitPrefix, code: gitMirrorSyncFailed}
	// check repository exists failed
	//
	// Description: Check repository exists failed. This can be caused by network problems, authentication issues, or the specified repository does not exist.
	//
	// en-US: Check repository exists failed
	ErrCheckRepositoryExistsFailed error = CustomError{prefix: errGitPrefix, code: gitCheckRepositoryExistsFailed}
	// create repository failed
	//
	// Description: Create repository failed. This can be caused by network problems, authentication issues.
	//
	// en-US: Create repository failed
	ErrCreateRepositoryFailed error = CustomError{prefix: errGitPrefix, code: gitCreateRepositoryFailed}
	//  delete repository failed
	//
	// Description: delete repository failed. This can be caused by network problems, authentication issues, or the specified repository does not exist.
	//
	// en-US: delete repository failed
	ErrDeleteRepositoryFailed error = CustomError{prefix: errGitPrefix, code: gitDeleteRepositoryFailed}
	// get repository failed
	//
	// Description: get repository failed. This can be caused by network problems, authentication issues, or the specified repository does not exist.
	//
	// en-US: get repository failed
	ErrGetRepositoryFailed error = CustomError{prefix: errGitPrefix, code: gitGetRepositoryFailed}
	// copy repository failed
	//
	// Description: copy repository failed. This can be caused by network problems, authentication issues, or the specified repository does not exist.
	//
	// en-US: copy repository failed
	ErrCopyRepositoryFailed error = CustomError{prefix: errGitPrefix, code: gitCopyRepositoryFailed}
	// replicate repository failed
	//
	// Description: replicate repository failed. This can be caused by network problems, authentication issues, or the specified repository does not exist.
	//
	// en-US: replicate repository failed
	ErrGitReplicateRepositoryFailed error = CustomError{prefix: errGitPrefix, code: gitReplicateRepositoryFailed}
	// get repository size failed
	//
	// Description: Get repository size failed. This can be caused by network problems, authentication issues, or the specified repository does not exist.
	//
	// en-US: Get repository size failed
	ErrGitGetRepositorySizeFailed error = CustomError{prefix: errGitPrefix, code: gitGetRepositorySizeFailed}

	// git get archive failed
	//
	// Description: Failed to get archive from git repository.
	//
	// en-US: Failed to get git archive
	ErrGitGetArchiveFailed error = CustomError{prefix: errGitPrefix, code: gitGetArchiveFailed}
	// the git url is invalid or malformed
	//
	// Description: The provided git URL is invalid or malformed. Please check the URL format and try again.
	//
	// en-US: Invalid git URL
	ErrGitInvalidURL error = CustomError{prefix: errGitPrefix, code: gitInvalidURL}
	// --- GIT-ERR-xxx: Git/Upload, Download, Resource Synchronization ---
	// using git in xnet-enabled repository error
	//
	// Description: Using git in xnet-enabled repository error. Git operations are not supported in repositories enabled with xnet.
	//
	// en-US: Using git in xnet-enabled repository error
	ErrUsingGitInXnetRepository error = CustomError{prefix: errGitPrefix, code: gitUsingGitInXnetRepository}
)

func FindCommitFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitFindCommitFailed,
		err:     err,
		context: ctx,
	}
}

func CommitFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitCommitFailed,
		err:     err,
		context: ctx,
	}
}

func CountCommitsFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitCountCommitsFailed,
		err:     err,
		context: ctx,
	}
}

func CommitNotFound(ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitCommitNotFound,
		err:     ErrGitCommitNotFound,
		context: ctx,
	}
}

func DiffFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitDiffFailed,
		err:     err,
		context: ctx,
	}
}

func FindBranchFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitFindBranchFailed,
		err:     err,
		context: ctx,
	}
}

func BranchNotFound(ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitBranchNotFound,
		err:     ErrGitBranchNotFound,
		context: ctx,
	}
}

func DeleteBranchFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitDeleteBranchFailed,
		err:     err,
		context: ctx,
	}
}

func CreateBranchFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitCreateBranchFailed,
		err:     err,
		context: ctx,
	}
}

func SetDefaultBranchFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitSetDefaultBranchFailed,
		err:     err,
		context: ctx,
	}
}

func GitFileNotFound(err error, ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitFileNotFound,
		err:     err,
		context: ctx,
	}
}

func ErrGitGetTreeEntryFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitGetTreeEntryFailed,
		err:     err,
		context: ctx,
	}
}

func ErrGitCommitFilesFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitCommitFilesFailed,
		err:     err,
		context: ctx,
	}
}

func ErrGitGetBlobsFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitGetBlobsFailed,
		err:     err,
		context: ctx,
	}
}

func ErrGitGetLfsPointersFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitGetLfsPointersFailed,
		err:     err,
		context: ctx,
	}
}

func ErrGitListLastCommitsForTreeFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitListLastCommitsForTreeFailed,
		err:     err,
		context: ctx,
	}
}

func ErrGitGetBlobInfoFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitGetBlobInfoFailed,
		err:     err,
		context: ctx,
	}
}

func ErrGitListFilesFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitListFilesFailed,
		err:     err,
		context: ctx,
	}
}

func ErrGitCreateMirrorFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitCreateMirrorFailed,
		err:     err,
		context: ctx,
	}
}

func ErrGitMirrorSyncFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitMirrorSyncFailed,
		err:     err,
		context: ctx,
	}
}

func ErrGitCheckRepositoryExistsFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitCheckRepositoryExistsFailed,
		err:     err,
		context: ctx,
	}
}

func ErrGitCreateRepositoryFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitCreateRepositoryFailed,
		err:     err,
		context: ctx,
	}
}

func ErrGitDeleteRepositoryFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitDeleteRepositoryFailed,
		err:     err,
		context: ctx,
	}
}

func ErrGitGetRepositoryFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitGetRepositoryFailed,
		err:     err,
		context: ctx,
	}
}

func ErrGitCopyRepositoryFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitCopyRepositoryFailed,
		err:     err,
		context: ctx,
	}
}

func ErrGitCreateForkFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitCreateForkFailed,
		err:     err,
		context: ctx,
	}
}

func GetRepositorySizeFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitGetRepositorySizeFailed,
		err:     err,
		context: ctx,
	}
}

func GetArchiveFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errGitPrefix,
		code:    gitGetArchiveFailed,
		err:     err,
		context: ctx,
	}
}

func GitInvalidURL(err error) error {
	return CustomError{
		prefix: errGitPrefix,
		code:   gitInvalidURL,
		err:    err,
	}
}
