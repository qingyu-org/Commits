package config

import (
	"strings"

	"github.com/artalkjs/artalk/v2/internal/config/meta"
)

// LegacyEnvPathMap 把旧版 Artalk 扁平布局的环境变量映射到新的文件路径。
//
// 新变量名（例如 ATK_SERVER_HOST）由 EnvPathMapCache 提供；旧变量名
// （例如 ATK_HOST）继续可用，两个都设置时新变量名优先。
var LegacyEnvPathMap = buildLegacyEnvPathMap()

func buildLegacyEnvPathMap() map[string]string {
	old := meta.GetEnvPathMapByModel(Config{})
	legacy := make(map[string]string, len(old))
	for env, oldPath := range old {
		if newPath := canonicalPath(oldPath); newPath != oldPath {
			legacy[env] = newPath
		}
	}

	// 以下别名无法从 Config 的 json tag 推导：
	// - allow_origins、mail_subject_to_admin 标了 json:"-"；
	// - 旧版顶层 notify.* 与新版 notify.admin.* 根名相同，需要显式重映射。
	legacy["ATK_ALLOW_ORIGINS"] = "server.trusted_domains.$$"
	legacy["ATK_ALLOW_ORIGINS_$$"] = "server.trusted_domains.$$"
	legacy["ATK_EMAIL_MAIL_SUBJECT_TO_ADMIN"] = "notify.admin.email.mail_subject"
	for env, path := range meta.GetEnvPathMapByModel(AdminNotifyConf{}) {
		legacy["ATK_NOTIFY_"+strings.TrimPrefix(env, meta.EnvPrefix)] = "notify.admin." + path
	}

	return legacy
}

// canonicalPath 把旧的扁平路径转换成 FileConfig 中的路径。
func canonicalPath(oldPath string) string {
	root, rest := oldPath, ""
	if i := strings.IndexByte(oldPath, '.'); i >= 0 {
		root, rest = oldPath[:i], oldPath[i:]
	}

	switch root {
	case "host", "port", "app_key", "debug", "locale", "timezone",
		"trusted_domains", "page_title_auto_fetch", "ssl", "http", "log":
		return "server." + root + rest

	case "db", "cache":
		return "storage." + root + rest

	case "site_default":
		return "site.name"
	case "site_url":
		return "site.url"

	case "console", "frontend", "ip_region", "img_upload", "captcha":
		return "site." + root + rest

	case "moderator":
		return "content.moderation" + rest
	case "ai_assistant":
		return "content.assistant" + rest

	case "email":
		return "notify.mail" + rest
	case "admin_notify":
		return "notify.admin" + rest

	case "login_timeout":
		return "auth.login_timeout"
	case "admin_users":
		return "auth.admin_users" + rest

	default:
		// security、auth 等本来就在新结构的相同路径上。
		return oldPath
	}
}
