package handler_test

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/artalkjs/artalk/v2/internal/config"
	"github.com/artalkjs/artalk/v2/server/common"
	"github.com/artalkjs/artalk/v2/server/handler"
	"github.com/stretchr/testify/require"
)

func TestConfigPublicViewAndAdminSettings(t *testing.T) {
	app, router := NewApiTestApp()
	t.Cleanup(func() { require.NoError(t, app.Cleanup()) })
	path := filepath.Join(t.TempDir(), "artalk.yml")
	const yaml = "server:\n  app_key: fixture-secret\n  locale: ja\nsite:\n  img_upload:\n    enabled: false\n"
	require.NoError(t, os.WriteFile(path, []byte(yaml), 0600))
	conf, err := config.NewFromFile(path)
	require.NoError(t, err)
	conf.Auth.Enabled = true
	app.SetConf(conf)
	handler.Conf(app.App, router)
	handler.SettingGet(app.App, router)
	admin, err := common.LoginGetUserToken(app.Dao().FindUserByID(1000), conf.AppKey, 60)
	require.NoError(t, err)

	public := flowRequest(t, router, http.MethodGet, "/conf", nil, "", http.StatusOK)
	require.NotContains(t, string(public), conf.AppKey)
	var data common.ConfData
	require.NoError(t, json.Unmarshal(public, &data))
	require.Equal(t, false, data.FrontendConf["imgUpload"])
	require.Equal(t, "ja", data.FrontendConf["locale"])
	require.ElementsMatch(t, []any{"dist/plugins/artalk-plugin-auth.js", "dist/i18n/ja.js"}, data.FrontendConf["pluginURLs"])

	require.NoError(t, json.Unmarshal(flowRequest(t, router, http.MethodGet, "/conf", nil, admin, http.StatusOK), &data))
	require.Equal(t, true, data.FrontendConf["imgUpload"])
	require.NoError(t, json.Unmarshal(flowRequest(t, router, http.MethodGet, "/conf", nil, "", http.StatusOK), &data))
	require.Equal(t, false, data.FrontendConf["imgUpload"])

	flowRequest(t, router, http.MethodGet, "/settings", nil, "", http.StatusForbidden)
	var settings handler.ResponseSettingGet
	require.NoError(t, json.Unmarshal(flowRequest(t, router, http.MethodGet, "/settings", nil, admin, http.StatusOK), &settings))
	require.Equal(t, yaml, settings.Yaml)
}

func TestSettingApplyNormalizesLegacyLayout(t *testing.T) {
	app, router := NewApiTestApp()
	t.Cleanup(func() { require.NoError(t, app.Cleanup()) })
	handler.SettingApply(app.App, router)

	dir, err := os.MkdirTemp("", "artk-legacy-apply-")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	path := filepath.Join(dir, "artalk.yml")
	const original = "server:\n  app_key: settings-test\n  timezone: Asia/Shanghai\n  locale: en\n"
	require.NoError(t, os.WriteFile(path, []byte(original), 0600))
	conf, err := config.NewFromFile(path)
	require.NoError(t, err)
	app.SetConf(conf)
	admin, err := common.LoginGetUserToken(app.Dao().FindUserByID(1000), conf.AppKey, 60)
	require.NoError(t, err)

	legacy := "app_key: legacy-apply\ntimezone: Asia/Shanghai\nsite_default: Legacy Site\ndb:\n  type: sqlite\n  file: " +
		filepath.ToSlash(filepath.Join(dir, "legacy.db")) + "\n"
	flowRequest(t, router, http.MethodPut, "/settings", handler.ParamsSettingApply{Yaml: legacy}, admin, http.StatusOK)

	onDisk, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Contains(t, string(onDisk), "server:")
	require.Contains(t, string(onDisk), "site:")
	require.NotContains(t, string(onDisk), "\nsite_default:")
	require.Equal(t, "Legacy Site", app.Conf().SiteDefault)
	require.Equal(t, "legacy-apply", app.Conf().AppKey)
}

func TestSettingApplyPreservesLastValidConfiguration(t *testing.T) {
	app, router := NewApiTestApp()
	t.Cleanup(func() { require.NoError(t, app.Cleanup()) })
	handler.SettingApply(app.App, router)

	dir := t.TempDir()
	path := filepath.Join(dir, "artalk.yml")
	const original = "server:\n  app_key: settings-test\n  timezone: Asia/Shanghai\n  locale: en\n"
	require.NoError(t, os.WriteFile(path, []byte(original), 0600))
	conf, err := config.NewFromFile(path)
	require.NoError(t, err)
	app.SetConf(conf)
	admin, err := common.LoginGetUserToken(app.Dao().FindUserByID(1000), conf.AppKey, 60)
	require.NoError(t, err)

	for _, invalid := range []string{"server:\n  locale: [", "server:\n  port: not-a-number"} {
		flowRequest(t, router, http.MethodPut, "/settings", handler.ParamsSettingApply{Yaml: invalid}, admin, http.StatusInternalServerError)
		onDisk, err := os.ReadFile(path)
		require.NoError(t, err)
		require.Equal(t, original, string(onDisk))
		require.Same(t, conf, app.Conf())
	}

	valid := original + "site:\n  name: Updated site\nstorage:\n  db:\n    type: sqlite\n    file: " + filepath.ToSlash(filepath.Join(dir, "restart.db")) + "\n"
	flowRequest(t, router, http.MethodPut, "/settings", handler.ParamsSettingApply{Yaml: valid}, admin, http.StatusOK)
	onDisk, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, valid, string(onDisk))
	require.Equal(t, path, app.Conf().GetCfgFileLoaded())
	require.Equal(t, "Updated site", app.Conf().SiteDefault)
	require.NotZero(t, app.Dao().FindSite("Updated site").ID)
}
