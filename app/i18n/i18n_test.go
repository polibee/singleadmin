package i18n_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"goravel/app/i18n"
)

func TestTranslateAndNormalize(t *testing.T) {
	assert.Equal(t, "en-US", i18n.NormalizeLocale("en-GB,en;q=0.9"))
	assert.Equal(t, "zh-CN", i18n.NormalizeLocale("zh-CN"))
	assert.Equal(t, "zh-CN", i18n.NormalizeLocale(""))

	assert.Equal(t, "系统设置已保存", i18n.T("zh-CN", "settings.saved"))
	assert.Equal(t, "System settings saved", i18n.T("en-US", "settings.saved"))
	assert.Equal(t, "Welcome back, Alice", i18n.T("en-US", "auth.welcome_back", map[string]any{"name": "Alice"}))
	assert.Equal(t, "欢迎回来，Alice", i18n.T("zh-CN", "auth.welcome_back", map[string]any{"name": "Alice"}))
}
