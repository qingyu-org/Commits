package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// Turnstile / reCAPTCHA / hCaptcha 共用 CaptchaProviderConf 后，三个块的
// YAML 与环境变量映射必须保持原样。
func TestCaptchaProviderConfiguration(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "artalk.yml")
	require.NoError(t, os.WriteFile(filename, []byte(`locale: en
captcha:
  turnstile:
    site_key: turnstile-site
  hcaptcha:
    secret_key: hcaptcha-secret
`), 0600))

	t.Setenv("ATK_CAPTCHA_RECAPTCHA_SITE_KEY", "recaptcha-site")
	t.Setenv("ATK_CAPTCHA_RECAPTCHA_SECRET_KEY", "recaptcha-secret")

	conf, err := NewFromFile(filename)
	require.NoError(t, err)

	require.Equal(t, "turnstile-site", conf.Captcha.Turnstile.SiteKey)
	require.Equal(t, "recaptcha-site", conf.Captcha.ReCaptcha.SiteKey)
	require.Equal(t, "recaptcha-secret", conf.Captcha.ReCaptcha.SecretKey)
	require.Equal(t, "hcaptcha-secret", conf.Captcha.HCaptcha.SecretKey)

	for _, path := range []string{
		"site.captcha.turnstile.site_key",
		"site.captcha.recaptcha.secret_key",
		"site.captcha.hcaptcha.secret_key",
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
