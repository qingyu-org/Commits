package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/artalkjs/artalk/v2/internal/log"
	"gopkg.in/yaml.v3"
)

// MigrateYAMLBytes 把旧版 Artalk 的扁平 YAML 布局转换为 FileConfig 的结构。
//
// 已经是新布局的文档原样返回，因此可以安全地重复执行。注释尽量挂在原来的
// 键上随节点一起移动；未知的顶层键会保留在文档中，不会被丢弃。
func MigrateYAMLBytes(src []byte) (out []byte, changed bool, err error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(src, &doc); err != nil {
		return nil, false, err
	}
	if len(doc.Content) == 0 {
		return src, false, nil
	}

	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return src, false, nil
	}

	newRoot, changed := migrateRoot(root)
	if !changed {
		return src, false, nil
	}
	doc.Content[0] = newRoot

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(detectYAMLIndent(src))
	if err := enc.Encode(&doc); err != nil {
		return nil, false, err
	}
	if err := enc.Close(); err != nil {
		return nil, false, err
	}
	return buf.Bytes(), true, nil
}

// MigrateFile 检测并重写配置文件。
//
// 旧文件会先备份为 `<原文件名>.bak-<时间戳>`，再原子替换。配置文件只读或
// 目录不可写时返回错误，调用方可以记录警告后继续使用内存中的迁移结果。
func MigrateFile(cfgFile string) (bool, error) {
	cfgFile = strings.TrimSpace(cfgFile)
	if cfgFile == "" {
		return false, nil
	}

	src, err := os.ReadFile(cfgFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}

	out, changed, err := MigrateYAMLBytes(src)
	if err != nil || !changed {
		return changed, err
	}

	mode := os.FileMode(0o600)
	if info, statErr := os.Stat(cfgFile); statErr == nil {
		mode = info.Mode().Perm()
	}

	backup, err := writeConfigBackup(cfgFile, src, mode)
	if err != nil {
		return false, fmt.Errorf("backup config file: %w", err)
	}

	tmpFile := cfgFile + ".tmp"
	if err := os.WriteFile(tmpFile, out, mode); err != nil {
		return false, err
	}
	if err := os.Rename(tmpFile, cfgFile); err != nil {
		_ = os.Remove(tmpFile)
		return false, err
	}

	log.Info("[Config] migrated the flat Artalk layout to the grouped layout, backup: " + filepath.Base(backup))
	return true, nil
}

// writeConfigBackup 以排他方式创建备份，避免同一秒内的两次迁移互相覆盖。
func writeConfigBackup(cfgFile string, src []byte, mode os.FileMode) (string, error) {
	base := cfgFile + ".bak-" + time.Now().Format("20060102-150405")
	for i := 0; ; i++ {
		name := base
		if i > 0 {
			name = fmt.Sprintf("%s-%d", base, i)
		}

		f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if _, err := f.Write(src); err != nil {
			_ = f.Close()
			_ = os.Remove(name)
			return "", err
		}
		if err := f.Close(); err != nil {
			_ = os.Remove(name)
			return "", err
		}
		return name, nil
	}
}

var sectionOrder = []string{"server", "storage", "site", "content", "security", "notify", "auth"}

// oldTopLevelKeys 是需要移动到新分组的顶层键（不包含 security / auth）。
var oldTopLevelKeys = map[string]bool{
	"host": true, "port": true, "app_key": true, "debug": true,
	"locale": true, "timezone": true, "trusted_domains": true,
	"page_title_auto_fetch": true, "ssl": true, "http": true, "log": true,
	"db": true, "cache": true,
	"site_default": true, "site_url": true, "console": true, "frontend": true,
	"ip_region": true, "img_upload": true, "captcha": true,
	"moderator": true, "ai_assistant": true,
	"email": true, "admin_notify": true,
	"login_timeout": true, "admin_users": true,
	"allow_origins": true,
}

// isLegacyNotify 判断顶层 notify 是旧版管理员通知，还是新布局的 mail/admin 段。
func isLegacyNotify(v *yaml.Node) bool {
	return v != nil && v.Kind == yaml.MappingNode && len(v.Content) > 0 &&
		!yamlMappingHas(v, "mail") && !yamlMappingHas(v, "admin")
}

func migrateRoot(root *yaml.Node) (*yaml.Node, bool) {
	values := map[string]*yaml.Node{}
	keys := map[string]*yaml.Node{}
	for i := 0; i+1 < len(root.Content); i += 2 {
		k, v := root.Content[i], root.Content[i+1]
		if k.Kind != yaml.ScalarNode {
			continue
		}
		values[k.Value] = v
		keys[k.Value] = k
	}

	hasOld := false
	for k := range oldTopLevelKeys {
		if keys[k] != nil {
			hasOld = true
			break
		}
	}
	// 顶层 notify 在新旧布局里都存在：旧版是管理员通知，新版是 mail/admin 段。
	if !hasOld && isLegacyNotify(values["notify"]) {
		hasOld = true
	}
	// 已经是新布局时，段内可能仍残留旧键（例如手动迁移过的文件），
	// 也需要走一次 normalizeDeprecated。
	if !hasOld {
		hasOld = hasDeprecatedKeys(values)
	}
	if !hasOld {
		return root, false
	}

	sections := map[string]*yaml.Node{}
	existed := map[string]bool{}
	for _, name := range sectionOrder {
		v := values[name]
		// 旧版顶层 notify 是管理员通知的内容，不是新布局的 notify 段。
		// 把它留给下面的旧键处理逻辑，避免段节点指向自身。
		if name == "notify" && isLegacyNotify(v) {
			continue
		}
		if v != nil && v.Kind == yaml.MappingNode {
			sections[name] = v
			existed[name] = true
		}
	}
	getSection := func(name string) *yaml.Node {
		if v := sections[name]; v != nil {
			return v
		}
		v := newYAMLMapping()
		sections[name] = v
		return v
	}

	moved := map[string]bool{}
	// 改名后的键节点仍留在旧 root 的 Content 中，按节点记录才能避免它
	// 被当成未知顶层键再次追加。
	movedNodes := map[*yaml.Node]bool{}
	move := func(oldKey, section, newKey string) {
		k, v := keys[oldKey], values[oldKey]
		if k == nil || oldKey == section {
			return
		}
		moved[oldKey] = true
		movedNodes[k] = true
		sec := getSection(section)
		if yamlMappingHas(sec, newKey) {
			// 新布局已经写入，旧键以新键为准，直接丢弃旧键。
			return
		}
		k.Value = newKey
		yamlMappingAppendPair(sec, k, v)
	}

	// 顶层标量 / 映射
	for _, k := range []string{
		"host", "port", "app_key", "debug", "locale", "timezone",
		"trusted_domains", "page_title_auto_fetch", "ssl", "http", "log",
	} {
		move(k, "server", k)
	}
	for _, k := range []string{"db", "cache"} {
		move(k, "storage", k)
	}
	move("site_default", "site", "name")
	move("site_url", "site", "url")
	for _, k := range []string{"console", "frontend", "ip_region", "img_upload", "captcha"} {
		move(k, "site", k)
	}
	move("moderator", "content", "moderation")
	move("ai_assistant", "content", "assistant")
	move("email", "notify", "mail")
	move("admin_notify", "notify", "admin")
	move("login_timeout", "auth", "login_timeout")
	move("admin_users", "auth", "admin_users")

	// 旧版顶层 allow_origins -> server.trusted_domains
	if k, v := keys["allow_origins"], values["allow_origins"]; k != nil {
		server := getSection("server")
		if !yamlMappingHas(server, "trusted_domains") {
			k.Value = "trusted_domains"
			yamlMappingAppendPair(server, k, v)
		}
		moved["allow_origins"] = true
		movedNodes[k] = true
	}

	// 旧版顶层 notify -> notify.admin
	// 注意新版也有一个顶层 notify 段（内含 mail / admin），不要把它当成旧键。
	if k, v := keys["notify"], values["notify"]; k != nil && isLegacyNotify(v) {
		notify := getSection("notify")
		if !yamlMappingHas(notify, "admin") {
			// 用新的 admin 键承载旧映射，不能把 notify 映射再塞回它自己。
			yamlMappingAppendPair(notify, newYAMLScalar("admin"), v)
		}
		// 复用原来的 notify 键节点，保留它上面的注释。
		existed["notify"] = true
		moved["notify"] = true
		movedNodes[k] = true
	}

	normalizeDeprecated(sections)

	newRoot := newYAMLMapping()
	for _, name := range sectionOrder {
		sec, ok := sections[name]
		if !ok || len(sec.Content) == 0 {
			continue
		}
		var keyNode *yaml.Node
		if existed[name] && keys[name] != nil {
			keyNode = keys[name]
		} else {
			keyNode = newYAMLScalar(name)
		}
		yamlMappingAppendPair(newRoot, keyNode, sec)
	}

	// 未知顶层键保持原样，放到最后；上游将来新增的段不会在迁移时丢失。
	for i := 0; i+1 < len(root.Content); i += 2 {
		k, v := root.Content[i], root.Content[i+1]
		if k.Kind != yaml.ScalarNode {
			continue
		}
		if moved[k.Value] || movedNodes[k] || isSectionKey(k.Value, sections, existed) {
			continue
		}
		yamlMappingAppendPair(newRoot, k, v)
	}

	return newRoot, true
}

func isSectionKey(key string, sections map[string]*yaml.Node, existed map[string]bool) bool {
	for _, name := range sectionOrder {
		if key == name && (existed[name] || sections[name] != nil) {
			return true
		}
	}
	return false
}

// hasDeprecatedKeys 检查新布局的段内是否还有需要清理的旧键。
func hasDeprecatedKeys(values map[string]*yaml.Node) bool {
	if site := values["site"]; site != nil {
		if captcha := yamlMappingValue(site, "captcha"); captcha != nil {
			if yamlMappingHas(captcha, "action_timeout") {
				return true
			}
			if geetest := yamlMappingValue(captcha, "geetest"); geetest != nil && yamlMappingHas(geetest, "enabled") {
				return true
			}
		}
	}
	if notify := values["notify"]; notify != nil {
		if mail := yamlMappingValue(notify, "mail"); mail != nil && yamlMappingHas(mail, "mail_subject_to_admin") {
			return true
		}
	}
	return false
}

// normalizeDeprecated 迁移段内已废弃的键，使写回的文件保持干净。
func normalizeDeprecated(sections map[string]*yaml.Node) {
	if site := sections["site"]; site != nil {
		if captcha := yamlMappingValue(site, "captcha"); captcha != nil {
			if yamlMappingHas(captcha, "action_timeout") {
				if yamlMappingHas(captcha, "action_reset") {
					yamlMappingDelete(captcha, "action_timeout")
				} else {
					yamlMappingKey(captcha, "action_timeout").Value = "action_reset"
				}
			}
			if geetest := yamlMappingValue(captcha, "geetest"); geetest != nil {
				yamlMappingDelete(geetest, "enabled")
			}
		}
	}

	if notify := sections["notify"]; notify != nil {
		mail := yamlMappingValue(notify, "mail")
		if mail != nil && yamlMappingHas(mail, "mail_subject_to_admin") {
			k := yamlMappingKey(mail, "mail_subject_to_admin")
			v := yamlMappingValue(mail, "mail_subject_to_admin")

			admin := yamlMappingValue(notify, "admin")
			if admin == nil {
				admin = newYAMLMapping()
				yamlMappingAppendPair(notify, newYAMLScalar("admin"), admin)
			}
			adminEmail := yamlMappingValue(admin, "email")
			if adminEmail == nil {
				adminEmail = newYAMLMapping()
				yamlMappingAppendPair(adminEmail, newYAMLScalar("enabled"), &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: "true"})
				yamlMappingAppendPair(admin, newYAMLScalar("email"), adminEmail)
			}
			if !yamlMappingHas(adminEmail, "mail_subject") {
				k.Value = "mail_subject"
				yamlMappingAppendPair(adminEmail, k, v)
			}
			// 无论是否采用旧值，都不能把它留在 notify.mail 里重复出现。
			yamlMappingRemovePair(mail, k)
		}
	}
}

func newYAMLMapping() *yaml.Node {
	return &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
}

func newYAMLScalar(value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
}

func yamlMappingKey(mapping *yaml.Node, key string) *yaml.Node {
	if mapping == nil || mapping.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return mapping.Content[i]
		}
	}
	return nil
}

func yamlMappingValue(mapping *yaml.Node, key string) *yaml.Node {
	if k := yamlMappingKey(mapping, key); k != nil {
		return mapping.Content[indexOfNode(mapping.Content, k)+1]
	}
	return nil
}

func yamlMappingHas(mapping *yaml.Node, key string) bool {
	return yamlMappingKey(mapping, key) != nil
}

func yamlMappingDelete(mapping *yaml.Node, key string) bool {
	if mapping == nil || mapping.Kind != yaml.MappingNode {
		return false
	}
	if k := yamlMappingKey(mapping, key); k != nil {
		return yamlMappingRemovePair(mapping, k)
	}
	return false
}

func yamlMappingRemovePair(mapping, keyNode *yaml.Node) bool {
	if mapping == nil || mapping.Kind != yaml.MappingNode {
		return false
	}
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i] == keyNode {
			mapping.Content = append(mapping.Content[:i], mapping.Content[i+2:]...)
			return true
		}
	}
	return false
}

func yamlMappingAppendPair(mapping, keyNode, valueNode *yaml.Node) {
	mapping.Content = append(mapping.Content, keyNode, valueNode)
}

func indexOfNode(nodes []*yaml.Node, target *yaml.Node) int {
	for i, n := range nodes {
		if n == target {
			return i
		}
	}
	return -1
}

// detectYAMLIndent 与 server/handler 的写入逻辑保持一致：沿用现有文件的缩进。
func detectYAMLIndent(src []byte) int {
	for _, line := range strings.Split(string(src), "\n") {
		trimmed := strings.TrimLeft(line, " ")
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || len(trimmed) == len(line) {
			continue
		}
		indent := len(line) - len(trimmed)
		if indent >= 4 {
			return indent
		}
		return 2
	}
	return 2
}
