package i18n

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestUserErrorTranslationKeys requires numeric user error codes in every supported language resource.
func TestUserErrorTranslationKeys(t *testing.T) {
	for _, lang := range []string{"en-US"} {
		t.Run(lang, func(t *testing.T) {
			data, err := i18nConfigFiles.ReadFile(lang + "/err_user.json")
			require.NoError(t, err)
			var messages map[string]json.RawMessage
			require.NoError(t, json.Unmarshal(data, &messages))
			for key := range messages {
				require.Regexp(t, `^error\.USER-ERR-[0-9]+$`, key)
			}
			for _, code := range []string{"26", "27", "28", "29", "30", "32", "33"} {
				require.Contains(t, messages, "error.USER-ERR-"+code)
			}
		})
	}
}

func TestInitLocalizersFromEmbedFile_DiscountWindowOverlap(t *testing.T) {
	InitLocalizersFromEmbedFile()

	// The admin discount form reports a duplicate discount through this code,
	// so every supported language must carry the message.
	cases := map[string]string{
		"en-US": "The user or organization already has a discount in the selected time range",
	}
	for lang, want := range cases {
		t.Run(lang, func(t *testing.T) {
			got, ok := TranslateText(lang, "error.ACT-ERR-8", "ACT-ERR-8")
			require.True(t, ok, "translation missing for ACT-ERR-8 in %s", lang)
			require.Equal(t, want, got)
		})
	}
}

func TestInitLocalizersFromEmbedFile_ImportErrors(t *testing.T) {
	InitLocalizersFromEmbedFile()

	cases := []struct {
		lang string
		code string
		want string
	}{
		{"en-US", "IMPORT-ERR-0", "The provided address is not a valid GitLab instance"},
		{"en-US", "IMPORT-ERR-1", "The GitLab instance is unreachable"},
		{"en-US", "IMPORT-ERR-2", "The access token is invalid or has expired. Please generate a new token and try again."},
		{"en-US", "IMPORT-ERR-3", "The access token does not have enough permission. Use a token with the read_api or api scope."},
		{"en-US", "IMPORT-ERR-4", "GitLab denied access. Check the account status, SSO enforcement, or IP allowlist."},
	}
	for _, c := range cases {
		t.Run(c.lang+"/"+c.code, func(t *testing.T) {
			got, ok := TranslateText(c.lang, "error."+c.code, c.code)
			require.True(t, ok, "translation missing for %s", c.code)
			require.Equal(t, c.want, got)
		})
	}
}

// TestAPIKeyLimitTranslations verifies the fixed message in every supported locale.
func TestAPIKeyLimitTranslations(t *testing.T) {
	InitLocalizersFromEmbedFile()
	for lang, want := range map[string]string{
		"en-US": "API key limit reached. Delete an unused key and try again.",
	} {
		t.Run(lang, func(t *testing.T) {
			got, ok := TranslateText(lang, "error.USER-ERR-31", "missing")
			require.True(t, ok)
			require.Equal(t, want, got)
		})
	}
}

// TestLicenseAlreadyImportedTranslations verifies the duplicate-import message
// in every supported locale.
func TestLicenseAlreadyImportedTranslations(t *testing.T) {
	InitLocalizersFromEmbedFile()
	for lang, want := range map[string]string{
		"en-US": "License already imported, delete the existing license before importing it again",
	} {
		t.Run(lang, func(t *testing.T) {
			got, ok := TranslateText(lang, "error.LICENSE-ERR-8", "missing")
			require.True(t, ok)
			require.Equal(t, want, got)
		})
	}
}

// TestAdminRoleInUseTranslations checks the deletion conflict message in each supported locale.
func TestAdminRoleInUseTranslations(t *testing.T) {
	InitLocalizersFromEmbedFile()
	for lang, want := range map[string]string{
		"en-US": "This role is still assigned to administrators. Remove their assignments before deleting it.",
	} {
		got, ok := TranslateText(lang, "error.SYS-ERR-10", "missing")
		require.True(t, ok, lang)
		require.Equal(t, want, got, lang)
	}
}
