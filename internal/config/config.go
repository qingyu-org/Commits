package config

import (
	"time"
)

// Config 是运行时使用的扁平内存结构。
//
// 为了让现有调用方（以及从上游延续下来的字段命名）保持稳定，结构体字段
// 仍是扁平的上游键名；但磁盘上的 artalk.yml 已经使用 FileConfig 的分组
// 布局。加载流程是：旧 YAML → MigrateYAMLBytes → FileConfig → toConfig，
// 因此不要在这里新增直接对应 YAML 的顶层键，也不要在业务代码里读取
// Config 的 koanf 标签。文件结构与运行时结构之间的转换集中在 schema.go。
type Config struct {
	AppKey         string                 `koanf:"app_key" json:"app_key"`                 // 加密密钥
	Debug          bool                   `koanf:"debug" json:"debug"`                     // 调试模式
	Locale         string                 `koanf:"locale" json:"locale"`                   // 语言
	TimeZone       string                 `koanf:"timezone" json:"timezone"`               // 时区
	Host           string                 `koanf:"host" json:"host"`                       // HTTP Server 监听 IP
	Port           int                    `koanf:"port" json:"port"`                       // HTTP Server 监听 Port
	DB             DBConf                 `koanf:"db" json:"db"`                           // 数据库配置
	HTTP           HTTPConf               `koanf:"http" json:"http"`                       // HTTP 配置
	Cache          CacheConf              `koanf:"cache" json:"cache"`                     // 缓存
	Log            LogConf                `koanf:"log" json:"log"`                         // 日志文件
	TrustedDomains []string               `koanf:"trusted_domains" json:"trusted_domains"` // 可信任的域名 (新)
	SSL            SSLConf                `koanf:"ssl" json:"ssl"`                         // SSL
	SiteDefault    string                 `koanf:"site_default" json:"site_default"`       // 默认站点名（当请求无指定 site_name 时使用）
	SiteURL        string                 `koanf:"site_url" json:"site_url"`               // 默认站点 URL
	AdminUsers     []AdminUserConf        `koanf:"admin_users" json:"admin_users"`         // 管理员账户
	LoginTimeout   int                    `koanf:"login_timeout" json:"login_timeout"`     // 登录超时
	Moderator      ModeratorConf          `koanf:"moderator" json:"moderator"`             // 评论审查
	AIAssistant    AIAssistantConf        `koanf:"ai_assistant" json:"ai_assistant"`       // AI 评论助手
	Captcha        CaptchaConf            `koanf:"captcha" json:"captcha"`                 // 验证码
	Security       SecurityConf           `koanf:"security" json:"security"`               // 安全防护（限频、封禁）
	Email          EmailConf              `koanf:"email" json:"email"`                     // 邮箱提醒
	IPRegion       IPRegionConf           `koanf:"ip_region" json:"ip_region"`             // IP 属地展示
	ImgUpload      ImgUploadConf          `koanf:"img_upload" json:"img_upload"`           // 图片上传
	AdminNotify    AdminNotifyConf        `koanf:"admin_notify" json:"admin_notify"`       // 其他通知方式
	Auth           AuthConf               `koanf:"auth" json:"auth"`                       // Social Login
	Console        ConsoleConf            `koanf:"console" json:"console"`                 // 控制台品牌信息与自定义 CSS / JS
	Frontend       map[string]interface{} `koanf:"frontend" json:"frontend"`

	PageTitleAutoFetch bool `koanf:"page_title_auto_fetch" json:"page_title_auto_fetch"` // 自动抓取页面标题（默认关闭）

	// system runtime produce data
	// ---------------------------

	cfgFile string
}

type HTTPConf struct {
	BodyLimit   int     `koanf:"body_limit" json:"body_limit"`     // 请求体大小限制 MB
	ProxyHeader *string `koanf:"proxy_header" json:"proxy_header"` // 代理头

	// 可信代理 IP / CIDR：只有来自这些地址的请求才会读取代理头
	TrustedProxies []string `koanf:"trusted_proxies" json:"trusted_proxies"`
}

func (c *HTTPConf) GetProxyHeader() string {
	if c.ProxyHeader == nil {
		return ""
	}
	return *c.ProxyHeader
}

type DBConf struct {
	Type DBType `koanf:"type" json:"type"`
	Dsn  string `koanf:"dsn" json:"dsn"` // 最高优先级

	File string `koanf:"file" json:"file"`
	Name string `koanf:"name" json:"name"`

	Host     string `koanf:"host" json:"host"`
	Port     int    `koanf:"port" json:"port"`
	User     string `koanf:"user" json:"user"`
	Password string `koanf:"password" json:"password"`

	TablePrefix string `koanf:"table_prefix" json:"table_prefix"`
	Charset     string `koanf:"charset" json:"charset"`
	SSL         bool   `koanf:"ssl" json:"ssl"`
	PrepareStmt *bool  `koanf:"prepare_stmt" json:"prepare_stmt"`

	ServerCaPath   string `koanf:"server_ca_path" json:"server_ca_path"`     // /path/to/server-ca.pem
	ClientCertPath string `koanf:"client_cert_path" json:"client_cert_path"` // /path/to/client-cert.pem
	ClientKeyPath  string `koanf:"client_key_path" json:"client_key_path"`   // /path/to/client-key.pem
}

type CacheConf struct {
	Enabled bool      `koanf:"enabled" json:"enabled"`
	Type    CacheType `koanf:"type" json:"type"`
	Expires int       `koanf:"expires" json:"expires"` // 过期时间
	WarmUp  bool      `koanf:"warm_up" json:"warm_up"` // 启动时缓存预热
	Server  string    `koanf:"server" json:"server"`   // 缓存服务器
	Redis   RedisConf `koanf:"redis" json:"redis"`
}

func (c *CacheConf) GetExpiresTime() int64 {
	if c.Expires == 0 {
		return int64(30 * time.Minute) // 默认 30min
	}

	if c.Expires == -1 {
		return -1 // Redis.KeepTTL = -1
	}

	return int64(time.Duration(c.Expires) * time.Minute)
}

type LogConf struct {
	Enabled  bool   `koanf:"enabled" json:"enabled"`
	Filename string `koanf:"filename" json:"filename"`
}

type SSLConf struct {
	Enabled  bool   `koanf:"enabled" json:"enabled"`
	CertPath string `koanf:"cert_path" json:"cert_path"`
	KeyPath  string `koanf:"key_path" json:"key_path"`
}

type AdminUserConf struct {
	Name         string `koanf:"name" json:"name"`
	Email        string `koanf:"email" json:"email"`
	Link         string `koanf:"link" json:"link"`
	Password     string `koanf:"password" json:"password"`
	BadgeName    string `koanf:"badge_name" json:"badge_name"`
	BadgeColor   string `koanf:"badge_color" json:"badge_color"`
	ReceiveEmail *bool  `koanf:"receive_email" json:"receive_email"`
}

type DBType string

const (
	TypeMySql      DBType = "mysql"
	TypeSQLite     DBType = "sqlite"
	TypePostgreSQL DBType = "pgsql"
	TypeMSSQL      DBType = "mssql"
)

type CacheType string

const (
	CacheTypeBuiltin  CacheType = "builtin" // 内建缓存
	CacheTypeRedis    CacheType = "redis"
	CacheTypeMemcache CacheType = "memcache"
)

// # Redis 配置
// redis:
//
//	network: "tcp"
//	username: ""
//	password: ""
//	db: 0
type RedisConf struct {
	Network  string `koanf:"network" json:"network"` // tcp or unix
	Username string `koanf:"username" json:"username"`
	Password string `koanf:"password" json:"password"`
	DB       int    `koanf:"db" json:"db"` // Redis 默认数据库 0
}
