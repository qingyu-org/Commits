package handler

import (
	"os"
	"sort"
	"strings"

	"github.com/artalkjs/artalk/v2/internal/config"
	"github.com/artalkjs/artalk/v2/internal/core"
	"github.com/artalkjs/artalk/v2/internal/i18n"
	"github.com/artalkjs/artalk/v2/server/common"
	"github.com/gofiber/fiber/v2"
)

type ResponseSettingGet struct {
	Yaml string   `json:"yaml"`
	Envs []string `json:"envs"`
}

// @Id           GetSettings
// @Summary      Get Settings
// @Description  Get settings from app config file
// @Tags         System
// @Security     ApiKeyAuth
// @Produce      json
// @Success      200  {object}  ResponseSettingGet
// @Failure      403  {object}  Map{msg=string}
// @Failure      500  {object}  Map{msg=string}
// @Router       /settings [get]
func SettingGet(app *core.App, router fiber.Router) {
	router.Get("/settings", common.AdminGuard(app, func(c *fiber.Ctx) error {
		dat, err := os.ReadFile(app.Conf().GetCfgFileLoaded())
		if err != nil {
			return common.RespError(c, 500, i18n.T("Config file read failed"))
		}

		// 即使配置文件因只读挂载没有在启动时重写，也让设置页拿到新布局。
		migrated, _, err := config.MigrateYAMLBytes(dat)
		if err != nil {
			return common.RespError(c, 500, "Config file migrate failed: "+err.Error())
		}

		return common.RespData(c, ResponseSettingGet{
			Yaml: string(migrated),
			Envs: configEnvs(),
		})
	}))
}

// configEnvs 返回 ATK_* 环境变量，并把旧变量名转换成规范路径对应的
// 新变量名，这样设置页就能正确地把字段标记为「由环境变量接管」。
func configEnvs() []string {
	legacy := map[string]string{}
	direct := map[string]string{}
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "ATK_") {
			continue
		}
		key, value, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		if path, isLegacy := config.LegacyEnvPathMap[key]; isLegacy {
			legacy[envNameForPath(path)] = value
			continue
		}
		direct[key] = value
	}

	merged := make(map[string]string, len(legacy)+len(direct))
	for key, value := range legacy {
		merged[key] = value
	}
	for key, value := range direct {
		merged[key] = value // 新变量名优先
	}

	keys := make([]string, 0, len(merged))
	for key := range merged {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	envs := make([]string, 0, len(keys))
	for _, key := range keys {
		envs = append(envs, key+"="+merged[key])
	}
	return envs
}

func envNameForPath(path string) string {
	// 简单类型数组的映射路径带 .$$ 后缀，而设置页的节点路径是数组本身。
	path = strings.TrimSuffix(path, ".$$")
	return "ATK_" + strings.ToUpper(strings.ReplaceAll(path, ".", "_"))
}
