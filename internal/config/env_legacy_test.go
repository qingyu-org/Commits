package config

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLegacyEnvironmentAliases(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "artalk.yml")
	write := func() *Config {
		conf, err := NewFromYAML(filename, []byte("site:\n  name: file-site\n"))
		require.NoError(t, err)
		return conf
	}

	t.Run("old names still work", func(t *testing.T) {
		t.Setenv("ATK_HOST", "203.0.113.1")
		t.Setenv("ATK_SITE_DEFAULT", "old-site")
		t.Setenv("ATK_CAPTCHA_ENABLED", "true")
		conf := write()
		require.Equal(t, "203.0.113.1", conf.Host)
		require.Equal(t, "old-site", conf.SiteDefault)
		require.True(t, conf.Captcha.Enabled)
	})

	t.Run("deprecated root aliases still work", func(t *testing.T) {
		t.Setenv("ATK_ALLOW_ORIGINS", "https://one.example.org https://two.example.org")
		t.Setenv("ATK_NOTIFY_NOISE_MODE", "true")
		t.Setenv("ATK_NOTIFY_TELEGRAM_ENABLED", "true")
		t.Setenv("ATK_EMAIL_MAIL_SUBJECT_TO_ADMIN", "old admin subject")
		conf := write()
		require.Equal(t, []string{"https://one.example.org", "https://two.example.org"}, conf.TrustedDomains)
		require.True(t, conf.AdminNotify.NoiseMode)
		require.True(t, conf.AdminNotify.Telegram.Enabled)
		require.Equal(t, "old admin subject", conf.AdminNotify.Email.MailSubject)
	})

	t.Run("new names win when both are set", func(t *testing.T) {
		t.Setenv("ATK_HOST", "203.0.113.2")
		t.Setenv("ATK_SERVER_HOST", "198.51.100.2")
		t.Setenv("ATK_SITE_DEFAULT", "old-site")
		t.Setenv("ATK_SITE_NAME", "new-site")
		conf := write()
		require.Equal(t, "198.51.100.2", conf.Host)
		require.Equal(t, "new-site", conf.SiteDefault)
	})
}
