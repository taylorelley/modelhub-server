// Package errorx provides structured error types and error codes for the Federation Adapter module.
// This file defines the FEDAP-ERR error code family used across the Federation Adapter service.
//
// Error codes follow the project convention: each error has a unique iota-based code under
// the "FEDAP-ERR" prefix, an exported sentinel variable for errors.Is() matching, and a
// factory function that wraps a cause error with contextual metadata.
package errorx

// errFederationAdapterPrefix is the error code prefix for all Federation Adapter errors.
// The literal FEDAP-ERR value is retained for compatibility with existing external error codes.
const errFederationAdapterPrefix = "FEDAP-ERR"

const (
	tokenExpired = iota
	tokenExchangeFailed
	siteFetchFailed
	siteUnavailable
	oauthAuthenticationFailed
	invalidToken
	userInfoFetchFailed
	proxyRequestProcessFailed
	oauthAccessDenied
	oauthCredentialProcessingFailed
	federationAdapterUnauthorized
	federationAdapterSyncRepoFailed
	applicationScopesFetchFailed
	federationAdapterRepositoryAlreadyExists
)

// Sentinel error variables for use with errors.Is().
// These carry no wrapped error or context; use the factory functions below
// when you need to attach a cause or contextual metadata.
var (
	// Description: Both access token and refresh token have expired. Please re-authorize to continue accessing the remote site.
	//
	// en-US: Token expired, please re-authorize
	ErrTokenExpired error = CustomError{prefix: errFederationAdapterPrefix, code: tokenExpired}

	// Description: Failed to exchange the access token for a scoped token via RFC 8693 Token Exchange.
	//
	// en-US: Token exchange failed
	ErrTokenExchangeFailed error = CustomError{prefix: errFederationAdapterPrefix, code: tokenExchangeFailed}

	// Description: Failed to load the specified federation site configuration. The site may not exist, or the upstream site registry lookup may have failed.
	//
	// en-US: Failed to get federation site
	ErrSiteFetchFailed error = CustomError{prefix: errFederationAdapterPrefix, code: siteFetchFailed}

	// Description: The remote federation site service is currently unavailable.
	//
	// en-US: Federation site unavailable
	ErrSiteUnavailable error = CustomError{prefix: errFederationAdapterPrefix, code: siteUnavailable}

	// Description: A general error occurred during the OAuth authentication flow that does not fall into a more specific federation adapter error category.
	//
	// en-US: OAuth authentication failed
	ErrOAuthAuthenticationFailed error = CustomError{prefix: errFederationAdapterPrefix, code: oauthAuthenticationFailed}

	// Description: The provided token is invalid or unauthorized and cannot be used to access the requested resource. It may be malformed, rejected by the remote service, or otherwise not accepted.
	//
	// en-US: Invalid token
	ErrInvalidToken error = CustomError{prefix: errFederationAdapterPrefix, code: invalidToken}

	// Description: Failed to fetch or parse user information from the remote OAuth provider after token exchange.
	//
	// en-US: Failed to fetch user information
	ErrUserInfoFetchFailed error = CustomError{prefix: errFederationAdapterPrefix, code: userInfoFetchFailed}

	// Description: Failed to process the fedap proxy request. This includes proxy URL build failures,
	// outbound request construction or execution failures, upstream response handling failures,
	// and response header processing failures.
	//
	// en-US: Failed to process fedap proxy request
	ErrProxyRequestProcess error = CustomError{prefix: errFederationAdapterPrefix, code: proxyRequestProcessFailed}

	// Description: The upstream OAuth provider returned access_denied because the user declined the authorization request.
	//
	// en-US: OAuth access denied
	ErrOAuthAccessDenied error = CustomError{prefix: errFederationAdapterPrefix, code: oauthAccessDenied}

	// Description: Failed to process locally issued OAuth credentials, such as encrypting tokens or persisting authorization records.
	//
	// en-US: OAuth credential processing failed
	ErrOAuthCredentialProcessingFailed error = CustomError{prefix: errFederationAdapterPrefix, code: oauthCredentialProcessingFailed}

	// Description: The current user has not authorized the requested federation site, or the local authorization is not usable.
	//
	// en-US: Federation adapter authorization required
	ErrFederationAdapterUnauthorized error = CustomError{prefix: errFederationAdapterPrefix, code: federationAdapterUnauthorized}

	// Description: Failed to sync the remote repository into a local repository, or failed to query the repository sync status.
	//
	// en-US: Failed to sync repository
	ErrFederationAdapterSyncRepoFailed error = CustomError{prefix: errFederationAdapterPrefix, code: federationAdapterSyncRepoFailed}

	// Description: Failed to fetch custom scopes from the remote Casdoor application. This may be caused by an unreachable server, invalid application ID, or an unexpected server response.
	//
	// en-US: Failed to fetch application scopes
	ErrApplicationScopesFetchFailed error = CustomError{prefix: errFederationAdapterPrefix, code: applicationScopesFetchFailed}

	// Description: The requested federation repository already exists locally, or the existing federation sync mapping conflicts with the requested repository.
	//
	// en-US: Repository already exists
	ErrFederationAdapterRepositoryAlreadyExists error = CustomError{prefix: errFederationAdapterPrefix, code: federationAdapterRepositoryAlreadyExists}
)

// TokenExpiredErr wraps err as a token-expired error with optional context.
func TokenExpiredErr(err error, ctx context) error {
	return CustomError{prefix: errFederationAdapterPrefix, code: tokenExpired, err: err, context: ctx}
}

// TokenExchangeFailedErr wraps err as an RFC 8693 Token Exchange failure with optional context.
func TokenExchangeFailedErr(err error, ctx context) error {
	return CustomError{prefix: errFederationAdapterPrefix, code: tokenExchangeFailed, err: err, context: ctx}
}

// SiteFetchFailedErr wraps err as a site-fetch-failed error with optional context.
func SiteFetchFailedErr(err error, ctx context) error {
	return CustomError{prefix: errFederationAdapterPrefix, code: siteFetchFailed, err: err, context: ctx}
}

// SiteUnavailableErr wraps err as a site-unavailable error with optional context.
func SiteUnavailableErr(err error, ctx context) error {
	return CustomError{prefix: errFederationAdapterPrefix, code: siteUnavailable, err: err, context: ctx}
}

// OAuthAuthenticationFailedErr wraps err as a general OAuth authentication flow failure with optional context.
func OAuthAuthenticationFailedErr(err error, ctx context) error {
	return CustomError{prefix: errFederationAdapterPrefix, code: oauthAuthenticationFailed, err: err, context: ctx}
}

// InvalidTokenErr wraps err as an invalid-token error with optional context.
func InvalidTokenErr(err error, ctx context) error {
	return CustomError{prefix: errFederationAdapterPrefix, code: invalidToken, err: err, context: ctx}
}

// UserInfoFetchFailedErr wraps err as a userinfo-fetch-failed error with optional context.
func UserInfoFetchFailedErr(err error, ctx context) error {
	return CustomError{prefix: errFederationAdapterPrefix, code: userInfoFetchFailed, err: err, context: ctx}
}

// ProxyRequestProcessErr wraps err as a general fedap proxy request processing failure with optional context.
func ProxyRequestProcessErr(err error, ctx context) error {
	return CustomError{prefix: errFederationAdapterPrefix, code: proxyRequestProcessFailed, err: err, context: ctx}
}

// OAuthAccessDeniedErr wraps err as an OAuth-access-denied error with optional context.
func OAuthAccessDeniedErr(err error, ctx context) error {
	return CustomError{prefix: errFederationAdapterPrefix, code: oauthAccessDenied, err: err, context: ctx}
}

// OAuthCredentialProcessingFailedErr wraps err as an OAuth-credential-processing-failed error with optional context.
func OAuthCredentialProcessingFailedErr(err error, ctx context) error {
	return CustomError{prefix: errFederationAdapterPrefix, code: oauthCredentialProcessingFailed, err: err, context: ctx}
}

// FederationAdapterUnauthorizedErr wraps err as a federation-adapter unauthorized error with optional context.
func FederationAdapterUnauthorizedErr(err error, ctx context) error {
	return CustomError{prefix: errFederationAdapterPrefix, code: federationAdapterUnauthorized, err: err, context: ctx}
}

// FederationAdapterSyncRepoFailedErr wraps err as a repository sync failure with optional context.
func FederationAdapterSyncRepoFailedErr(err error, ctx context) error {
	return CustomError{prefix: errFederationAdapterPrefix, code: federationAdapterSyncRepoFailed, err: err, context: ctx}
}

// ApplicationScopesFetchFailedErr wraps err as an application-scopes-fetch-failed error with optional context.
func ApplicationScopesFetchFailedErr(err error, ctx context) error {
	return CustomError{prefix: errFederationAdapterPrefix, code: applicationScopesFetchFailed, err: err, context: ctx}
}

// FederationAdapterRepositoryAlreadyExistsErr wraps err as a federation repository conflict with optional context.
func FederationAdapterRepositoryAlreadyExistsErr(err error, ctx context) error {
	return CustomError{prefix: errFederationAdapterPrefix, code: federationAdapterRepositoryAlreadyExists, err: err, context: ctx}
}
