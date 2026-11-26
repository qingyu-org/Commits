package config

// FileConfig 是配置文件（YAML）的规范结构。
//
// 运行时仍使用扁平的 Config，避免把字段重命名扩散到所有调用方；文件
// 的读取、迁移和环境变量映射都以这里为准。旧的 Artalk 扁平布局会在
// 加载时先转换成这个结构（见 migrate.go），因此应用代码不需要同时
// 理解两套键名。
type FileConfig struct {
	Server   ServerConf   `json:"server" koanf:"server"`
	Storage  StorageConf  `json:"storage" koanf:"storage"`
	Site     SiteConf     `json:"site" koanf:"site"`
	Content  ContentConf  `json:"content" koanf:"content"`
	Security SecurityConf `json:"security" koanf:"security"`
	Notify   NotifyConf   `json:"notify" koanf:"notify"`
	Auth     AuthConf     `json:"auth" koanf:"auth"`
}

// ServerConf 是进程级运行参数。
type ServerConf struct {
	Host               string   `json:"host" koanf:"host"`
	Port               int      `json:"port" koanf:"port"`
	AppKey             string   `json:"app_key" koanf:"app_key"`
	Debug              bool     `json:"debug" koanf:"debug"`
	Locale             string   `json:"locale" koanf:"locale"`
	TimeZone           string   `json:"timezone" koanf:"timezone"`
	TrustedDomains     []string `json:"trusted_domains" koanf:"trusted_domains"`
	PageTitleAutoFetch bool     `json:"page_title_auto_fetch" koanf:"page_title_auto_fetch"`
	SSL                SSLConf  `json:"ssl" koanf:"ssl"`
	HTTP               HTTPConf `json:"http" koanf:"http"`
	Log                LogConf  `json:"log" koanf:"log"`
}

type StorageConf struct {
	DB    DBConf    `json:"db" koanf:"db"`
	Cache CacheConf `json:"cache" koanf:"cache"`
}

// SiteConf 是站点自身的行为与外观。
type SiteConf struct {
	Name      string                 `json:"name" koanf:"name"`
	URL       string                 `json:"url" koanf:"url"`
	Console   ConsoleConf            `json:"console" koanf:"console"`
	Frontend  map[string]interface{} `json:"frontend" koanf:"frontend"`
	IPRegion  IPRegionConf           `json:"ip_region" koanf:"ip_region"`
	ImgUpload ImgUploadConf          `json:"img_upload" koanf:"img_upload"`
	Captcha   CaptchaConf            `json:"captcha" koanf:"captcha"`
}

// ContentConf 是评论内容处理相关的配置。
type ContentConf struct {
	Moderation ModeratorConf   `json:"moderation" koanf:"moderation"`
	Assistant  AIAssistantConf `json:"assistant" koanf:"assistant"`
}

// NotifyConf 是邮件发送与管理员通知。
type NotifyConf struct {
	Mail  EmailConf       `json:"mail" koanf:"mail"`   // 邮件发送（评论回复、验证码等共用）
	Admin AdminNotifyConf `json:"admin" koanf:"admin"` // 管理员通知方式
}

// toConfig 把文件结构映射为运行时使用的扁平 Config。
func (fc *FileConfig) toConfig() *Config {
	return &Config{
		AppKey:             fc.Server.AppKey,
		Debug:              fc.Server.Debug,
		Locale:             fc.Server.Locale,
		TimeZone:           fc.Server.TimeZone,
		Host:               fc.Server.Host,
		Port:               fc.Server.Port,
		DB:                 fc.Storage.DB,
		HTTP:               fc.Server.HTTP,
		Cache:              fc.Storage.Cache,
		Log:                fc.Server.Log,
		TrustedDomains:     fc.Server.TrustedDomains,
		SSL:                fc.Server.SSL,
		SiteDefault:        fc.Site.Name,
		SiteURL:            fc.Site.URL,
		AdminUsers:         fc.Auth.AdminUsers,
		LoginTimeout:       fc.Auth.LoginTimeout,
		Moderator:          fc.Content.Moderation,
		AIAssistant:        fc.Content.Assistant,
		Captcha:            fc.Site.Captcha,
		Security:           fc.Security,
		Email:              fc.Notify.Mail,
		IPRegion:           fc.Site.IPRegion,
		ImgUpload:          fc.Site.ImgUpload,
		AdminNotify:        fc.Notify.Admin,
		Auth:               fc.Auth,
		Console:            fc.Site.Console,
		Frontend:           fc.Site.Frontend,
		PageTitleAutoFetch: fc.Server.PageTitleAutoFetch,
	}
}
