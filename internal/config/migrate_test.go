package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

const legacyConfigFixture = `# 旧版 Artalk 扁平配置
app_key: legacy-key
host: 127.0.0.1
port: 23366
locale: zh-CN
site_default: Old Site
site_url: https://old.example.org
login_timeout: 123
admin_users:
  - name: admin
    email: admin@example.org
db:
  type: sqlite
  file: ./data/old.db
cache:
  enabled: false
moderator:
  pending_default: true
  ai:
    enabled: true
ai_assistant:
  enabled: true
captcha:
  enabled: true
  action_timeout: 42
console:
  name: Old Console
email:
  enabled: true
  mail_subject_to_admin: Old Admin Subject
admin_notify:
  noise_mode: true
security:
  enabled: true
auth:
  enabled: true
allow_origins:
  - https://old.example.org
unknown_key: keep-me
`

func decodeYAMLMap(t *testing.T, data []byte) map[string]any {
	t.Helper()
	var out map[string]any
	require.NoError(t, yaml.Unmarshal(data, &out))
	return out
}

func yamlPath(t *testing.T, root map[string]any, path ...string) any {
	t.Helper()
	var current any = root
	for _, part := range path {
		m, ok := current.(map[string]any)
		require.True(t, ok, "path %v is not a mapping at %q", path, part)
		current, ok = m[part]
		require.True(t, ok, "missing path %v", path)
	}
	return current
}

func TestMigrateLegacyYAMLLayout(t *testing.T) {
	out, changed, err := MigrateYAMLBytes([]byte(legacyConfigFixture))
	require.NoError(t, err)
	require.True(t, changed)

	doc := decodeYAMLMap(t, out)
	for _, section := range []string{"server", "storage", "site", "content", "security", "notify", "auth"} {
		require.Contains(t, doc, section, "missing section %s\n%s", section, out)
	}
	require.Equal(t, "keep-me", doc["unknown_key"], "unknown top-level keys must survive")
	require.Contains(t, string(out), "# 旧版 Artalk 扁平配置", "comments move with their keys")

	require.Equal(t, "legacy-key", yamlPath(t, doc, "server", "app_key"))
	require.Equal(t, "127.0.0.1", yamlPath(t, doc, "server", "host"))
	require.Equal(t, "Old Site", yamlPath(t, doc, "site", "name"))
	require.Equal(t, "https://old.example.org", yamlPath(t, doc, "site", "url"))
	require.Equal(t, "./data/old.db", yamlPath(t, doc, "storage", "db", "file"))
	require.Equal(t, true, yamlPath(t, doc, "content", "moderation", "pending_default"))
	require.Equal(t, true, yamlPath(t, doc, "content", "moderation", "ai", "enabled"))
	require.Equal(t, true, yamlPath(t, doc, "content", "assistant", "enabled"))
	require.Equal(t, "Old Console", yamlPath(t, doc, "site", "console", "name"))
	require.Equal(t, true, yamlPath(t, doc, "notify", "mail", "enabled"))
	require.Equal(t, "Old Admin Subject", yamlPath(t, doc, "notify", "admin", "email", "mail_subject"))
	require.NotContains(t, yamlPathMap(t, doc, "notify", "mail"), "mail_subject_to_admin")
	require.NotContains(t, yamlPathMap(t, doc, "notify", "mail"), "mail_subject")
	require.Equal(t, true, yamlPath(t, doc, "notify", "admin", "noise_mode"))
	require.Equal(t, 123, yamlPath(t, doc, "auth", "login_timeout"))
	require.Len(t, yamlPath(t, doc, "auth", "admin_users"), 1)
	require.Equal(t, true, yamlPath(t, doc, "security", "enabled"))
	require.Equal(t, true, yamlPath(t, doc, "auth", "enabled"))
	require.Equal(t, []any{"https://old.example.org"}, yamlPath(t, doc, "server", "trusted_domains"))

	// 已废弃的键被折叠到新位置，不再留在文件里。
	require.Equal(t, 42, yamlPath(t, doc, "site", "captcha", "action_reset"))
	_, hasTimeout := yamlPathMap(t, doc, "site", "captcha")["action_timeout"]
	require.False(t, hasTimeout)
	_, hasDeprecatedNotify := doc["notify_tpl"]
	require.False(t, hasDeprecatedNotify)
	_, hasAllowOrigins := doc["allow_origins"]
	require.False(t, hasAllowOrigins)

	// 幂等：新布局再次迁移不应产生任何变化。
	again, changedAgain, err := MigrateYAMLBytes(out)
	require.NoError(t, err)
	require.False(t, changedAgain)
	require.Equal(t, out, again)
}

func yamlPathMap(t *testing.T, root map[string]any, path ...string) map[string]any {
	t.Helper()
	value, ok := yamlPath(t, root, path...).(map[string]any)
	require.True(t, ok)
	return value
}

func TestNewFromYAMLLegacyLayout(t *testing.T) {
	conf, err := NewFromYAML(filepath.Join(t.TempDir(), "artalk.yml"), []byte(legacyConfigFixture))
	require.NoError(t, err)

	require.Equal(t, "legacy-key", conf.AppKey)
	require.Equal(t, "127.0.0.1", conf.Host)
	require.Equal(t, "Old Site", conf.SiteDefault)
	require.Equal(t, "https://old.example.org", conf.SiteURL)
	require.Equal(t, []string{"https://old.example.org"}, conf.TrustedDomains)
	require.Equal(t, "./data/old.db", conf.DB.File)
	require.True(t, conf.Moderator.PendingDefault)
	require.True(t, conf.Moderator.AI.Enabled)
	require.True(t, conf.AIAssistant.Enabled)
	require.True(t, conf.Captcha.Enabled)
	require.Equal(t, 42, conf.Captcha.ActionReset, "action_timeout should map to action_reset")
	require.Equal(t, "Old Console", conf.Console.Name)
	require.True(t, conf.Email.Enabled)
	require.Equal(t, "Old Admin Subject", conf.AdminNotify.Email.MailSubject)
	require.True(t, conf.AdminNotify.NoiseMode)
	require.Equal(t, 123, conf.LoginTimeout)
	require.Len(t, conf.AdminUsers, 1)
	require.True(t, conf.Security.Enabled)
	require.True(t, conf.Auth.Enabled)
}

func TestMigrateFileWritesBackupAndIsIdempotent(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "artalk.yml")
	require.NoError(t, os.WriteFile(file, []byte(legacyConfigFixture), 0o600))

	changed, err := MigrateFile(file)
	require.NoError(t, err)
	require.True(t, changed)

	migrated, err := os.ReadFile(file)
	require.NoError(t, err)
	require.Contains(t, string(migrated), "server:")
	require.NotContains(t, string(migrated), "\nsite_default:")

	backups, err := filepath.Glob(file + ".bak-*")
	require.NoError(t, err)
	require.Len(t, backups, 1)
	backup, err := os.ReadFile(backups[0])
	require.NoError(t, err)
	require.Equal(t, legacyConfigFixture, string(backup))

	changed, err = MigrateFile(file)
	require.NoError(t, err)
	require.False(t, changed)
}

func TestConfigBackupDoesNotOverwrite(t *testing.T) {
	cfgFile := filepath.Join(t.TempDir(), "artalk.yml")

	first, err := writeConfigBackup(cfgFile, []byte("first"), 0600)
	require.NoError(t, err)
	second, err := writeConfigBackup(cfgFile, []byte("second"), 0600)
	require.NoError(t, err)
	require.NotEqual(t, first, second)

	firstData, err := os.ReadFile(first)
	require.NoError(t, err)
	require.Equal(t, "first", string(firstData))
	secondData, err := os.ReadFile(second)
	require.NoError(t, err)
	require.Equal(t, "second", string(secondData))
}

func TestMigratePrefersNewKeysOverLegacyDuplicates(t *testing.T) {
	const mixed = `server:
  host: new-host
host: old-host
site:
  name: new-site
site_default: old-site
`
	out, changed, err := MigrateYAMLBytes([]byte(mixed))
	require.NoError(t, err)
	require.True(t, changed)

	doc := decodeYAMLMap(t, out)
	require.Equal(t, "new-host", yamlPath(t, doc, "server", "host"))
	require.Equal(t, "new-site", yamlPath(t, doc, "site", "name"))
	require.NotContains(t, doc, "host")
	require.NotContains(t, doc, "site_default")
}

func TestCanonicalTemplateLoads(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "conf", "artalk.example.zh-CN.yml"))
	require.NoError(t, err)

	conf, err := NewFromYAML("artalk.yml", data)
	require.NoError(t, err)
	require.Equal(t, "默认站点", conf.SiteDefault)
	require.Equal(t, 23366, conf.Port)
	require.Equal(t, TypeImage, conf.Captcha.CaptchaType)
	require.Equal(t, 259200, conf.LoginTimeout)
	require.True(t, conf.Captcha.Enabled)
	require.Equal(t, 90, conf.Security.EventRetentionDays)
}

func TestMigrateNewLayoutIsNoop(t *testing.T) {
	const current = `server:
  app_key: current-key
site:
  name: Current Site
notify:
  mail:
    enabled: true
  admin:
    noise_mode: false
`
	out, changed, err := MigrateYAMLBytes([]byte(current))
	require.NoError(t, err)
	require.False(t, changed)
	require.Equal(t, current, string(out))
}

func TestMigrateNormalizesDeprecatedNestedKeys(t *testing.T) {
	const grouped = `site:
  name: Current Site
  captcha:
    enabled: true
    action_timeout: 42
    geetest:
      enabled: true
      captcha_id: geetest-id
notify:
  mail:
    enabled: true
    mail_subject_to_admin: Admin Subject
`
	out, changed, err := MigrateYAMLBytes([]byte(grouped))
	require.NoError(t, err)
	require.True(t, changed)

	doc := decodeYAMLMap(t, out)
	require.Equal(t, 42, yamlPath(t, doc, "site", "captcha", "action_reset"))
	_, hasTimeout := yamlPathMap(t, doc, "site", "captcha")["action_timeout"]
	require.False(t, hasTimeout)
	_, hasGeetestEnabled := yamlPathMap(t, doc, "site", "captcha", "geetest")["enabled"]
	require.False(t, hasGeetestEnabled)
	require.Equal(t, "Admin Subject", yamlPath(t, doc, "notify", "admin", "email", "mail_subject"))
	require.NotContains(t, yamlPathMap(t, doc, "notify", "mail"), "mail_subject_to_admin")

	again, changedAgain, err := MigrateYAMLBytes(out)
	require.NoError(t, err)
	require.False(t, changedAgain)
	require.Equal(t, out, again)
}

func TestMigrateLegacyNotifySection(t *testing.T) {
	out, changed, err := MigrateYAMLBytes([]byte("notify:\n  noise_mode: true\n  notify_pending: true\n"))
	require.NoError(t, err)
	require.True(t, changed)

	doc := decodeYAMLMap(t, out)
	require.Equal(t, true, yamlPath(t, doc, "notify", "admin", "noise_mode"))
	require.Equal(t, true, yamlPath(t, doc, "notify", "admin", "notify_pending"))
	_, stillAtRoot := yamlPathMap(t, doc, "notify")["noise_mode"]
	require.False(t, stillAtRoot, "legacy admin fields must be nested under notify.admin")

	again, changedAgain, err := MigrateYAMLBytes(out)
	require.NoError(t, err)
	require.False(t, changedAgain)
	require.Equal(t, out, again)
}

func TestAllExampleConfigsUseGroupedLayout(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "conf", "artalk.example*.yml"))
	require.NoError(t, err)
	require.NotEmpty(t, files)

	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			data, err := os.ReadFile(file)
			require.NoError(t, err)

			_, changed, err := MigrateYAMLBytes(data)
			require.NoError(t, err)
			require.False(t, changed, "%s is not in the grouped layout", file)

			_, err = NewFromYAML("artalk.yml", data)
			require.NoError(t, err)
		})
	}
}
