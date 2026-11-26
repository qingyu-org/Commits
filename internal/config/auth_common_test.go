package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// 标准 OAuth 服务商共用 OAuthClientConf 后，YAML 与环境变量映射必须保持原样。
func TestCommonOAuthProviderConfiguration(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "artalk.yml")
	require.NoError(t, os.WriteFile(filename, []byte(`locale: en
auth:
  github:
    client_id: file-client
  gitlab:
    enabled: true
`), 0600))

	t.Setenv("ATK_AUTH_GITHUB_ENABLED", "true")
	t.Setenv("ATK_AUTH_GITHUB_CLIENT_SECRET", "env-secret")
	t.Setenv("ATK_AUTH_GITLAB_CLIENT_ID", "env-gitlab")

	conf, err := NewFromFile(filename)
	require.NoError(t, err)

	require.True(t, conf.Auth.Github.Enabled)
	require.Equal(t, "file-client", conf.Auth.Github.ClientID)
	require.Equal(t, "env-secret", conf.Auth.Github.ClientSecret)
	require.True(t, conf.Auth.Gitlab.Enabled)
	require.Equal(t, "env-gitlab", conf.Auth.Gitlab.ClientID)

	for _, path := range []string{
		"auth.github.enabled",
		"auth.github.client_id",
		"auth.github.client_secret",
		"auth.gitlab.client_id",
	} {
		found := false
		for _, option := range OptionsMetaCache {
			if option.Path == path && option.AllowsSet {
				found = true
				break
			}
		}
		require.True(t, found, "missing settings metadata for %s", path)
	}
}
