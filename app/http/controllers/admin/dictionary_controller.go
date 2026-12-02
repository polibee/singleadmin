package admin

import (
	"strings"

	contractshttp "github.com/goravel/framework/contracts/http"
	"gorm.io/gorm"

	"goravel/app/database"
	"goravel/app/http/resources"
	"goravel/app/i18n"
	"goravel/app/inertia"
	"goravel/app/models"
)

type DictionaryController struct{}

func NewDictionaryController() *DictionaryController {
	return &DictionaryController{}
}

func (c *DictionaryController) Index(ctx contractshttp.Context) contractshttp.Response {
	db := database.DB()
	var list []models.Dictionary
	db.Preload("Items", func(tx *gorm.DB) *gorm.DB {
		return tx.Order("sort asc, id asc")
	}).Order("id asc").Find(&list)

	out := make([]resources.DictionaryResource, 0, len(list))
	for _, d := range list {
		out = append(out, resources.NewDictionaryResource(d))
	}

	return inertia.Render(ctx, "Dictionaries/Index", map[string]any{
		"dictionaries": out,
	})
}

type dictPayload struct {
	Name        string `json:"name"`
	Code        string `json:"code"`
	Description string `json:"description"`
}

func (c *DictionaryController) Store(ctx contractshttp.Context) contractshttp.Response {
	var p dictPayload
	_ = ctx.Request().Bind(&p)
	name := strings.TrimSpace(p.Name)
	code := strings.TrimSpace(strings.ToLower(p.Code))
	if name == "" || code == "" {
		return inertia.RedirectBackWithErrors(ctx, map[string]string{"name": "名称和编码不能为空"})
	}
	dict := models.Dictionary{Name: name, Code: code, Description: strings.TrimSpace(p.Description)}
	if err := database.DB().Create(&dict).Error; err != nil {
		return inertia.RedirectBackWithErrors(ctx, map[string]string{"code": "字典编码已存在"})
	}
	return inertia.RedirectWithFlash(ctx, "/admin/dictionaries", "success", i18n.TCtx(ctx, "dictionaries.created"))
}

func (c *DictionaryController) Update(ctx contractshttp.Context) contractshttp.Response {
	id := ctx.Request().RouteInt("id")
	var dict models.Dictionary
	if err := database.DB().First(&dict, id).Error; err != nil {
		return inertia.RedirectWithFlash(ctx, "/admin/dictionaries", "error", "Not found")
	}
	var p dictPayload
	_ = ctx.Request().Bind(&p)
	dict.Name = strings.TrimSpace(p.Name)
	dict.Code = strings.TrimSpace(strings.ToLower(p.Code))
	dict.Description = strings.TrimSpace(p.Description)
	if err := database.DB().Save(&dict).Error; err != nil {
		return inertia.RedirectBackWithErrors(ctx, map[string]string{"code": "更新失败"})
	}
	return inertia.RedirectWithFlash(ctx, "/admin/dictionaries", "success", i18n.TCtx(ctx, "dictionaries.updated"))
}

func (c *DictionaryController) Destroy(ctx contractshttp.Context) contractshttp.Response {
	id := ctx.Request().RouteInt("id")
	db := database.DB()
	db.Where("dictionary_id = ?", id).Delete(&models.DictionaryItem{})
	db.Delete(&models.Dictionary{}, id)
	return inertia.RedirectWithFlash(ctx, "/admin/dictionaries", "success", i18n.TCtx(ctx, "dictionaries.deleted"))
}

type dictItemPayload struct {
	DictionaryID uint   `json:"dictionary_id"`
	Label        string `json:"label"`
	Value        string `json:"value"`
	BadgeColor   string `json:"badge_color"`
	Sort         int    `json:"sort"`
	IsActive     bool   `json:"is_active"`
}

func (c *DictionaryController) StoreItem(ctx contractshttp.Context) contractshttp.Response {
	var p dictItemPayload
	_ = ctx.Request().Bind(&p)
	if p.DictionaryID == 0 || strings.TrimSpace(p.Label) == "" || strings.TrimSpace(p.Value) == "" {
		return inertia.RedirectBackWithErrors(ctx, map[string]string{"label": "标签和值不能为空"})
	}
	color := strings.TrimSpace(p.BadgeColor)
	if color == "" {
		color = "secondary"
	}
	item := models.DictionaryItem{
		DictionaryID: p.DictionaryID,
		Label:        strings.TrimSpace(p.Label),
		Value:        strings.TrimSpace(p.Value),
		BadgeColor:   color,
		Sort:         p.Sort,
		IsActive:     p.IsActive,
	}
	_ = database.DB().Create(&item).Error
	return inertia.RedirectWithFlash(ctx, "/admin/dictionaries", "success", i18n.TCtx(ctx, "dictionaries.item_created"))
}

func (c *DictionaryController) UpdateItem(ctx contractshttp.Context) contractshttp.Response {
	id := ctx.Request().RouteInt("id")
	var item models.DictionaryItem
	if err := database.DB().First(&item, id).Error; err != nil {
		return inertia.RedirectWithFlash(ctx, "/admin/dictionaries", "error", "Not found")
	}
	var p dictItemPayload
	_ = ctx.Request().Bind(&p)
	item.Label = strings.TrimSpace(p.Label)
	item.Value = strings.TrimSpace(p.Value)
	if p.BadgeColor != "" {
		item.BadgeColor = p.BadgeColor
	}
	item.Sort = p.Sort
	item.IsActive = p.IsActive
	_ = database.DB().Save(&item).Error
	return inertia.RedirectWithFlash(ctx, "/admin/dictionaries", "success", i18n.TCtx(ctx, "dictionaries.item_updated"))
}

func (c *DictionaryController) DestroyItem(ctx contractshttp.Context) contractshttp.Response {
	id := ctx.Request().RouteInt("id")
	database.DB().Delete(&models.DictionaryItem{}, id)
	return inertia.RedirectWithFlash(ctx, "/admin/dictionaries", "success", i18n.TCtx(ctx, "dictionaries.item_deleted"))
}
