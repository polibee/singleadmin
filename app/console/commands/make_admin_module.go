package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/console/command"
)

// MakeAdminModule scaffolds a complete backend + Vue 3 CRUD module in one command.
type MakeAdminModule struct{}

func (c *MakeAdminModule) Signature() string {
	return "make:admin-module"
}

func (c *MakeAdminModule) Description() string {
	return "Scaffold a full-stack admin CRUD module (Model, Resource, Controller, Vue Page)"
}

func (c *MakeAdminModule) Extend() command.Extend {
	return command.Extend{Category: "make"}
}

func (c *MakeAdminModule) Handle(ctx console.Context) error {
	name := strings.TrimSpace(ctx.Argument(0))
	if name == "" {
		return fmt.Errorf("please specify a module name, e.g. `go run . artisan make:admin-module Product`")
	}

	files, err := ScaffoldAdminModule(".", name)
	if err != nil {
		return err
	}

	for _, f := range files {
		ctx.Info("Created: " + f)
	}

	snake := toSnakeCase(name)
	plural := pluralize(snake)
	pascal := toPascalCase(name)
	ctx.Success(fmt.Sprintf("Admin module %s scaffolded!", pascal))
	ctx.Line("Next steps:")
	ctx.Line(fmt.Sprintf("  1. Register &models.%s{} in app/providers/database_service_provider.go", pascal))
	ctx.Line(fmt.Sprintf("  2. Register routes for /admin/%s in routes/web.go using admin.New%sController()", plural, pascal))
	ctx.Line(fmt.Sprintf("  3. Add menu item /admin/%s in Menus management (or database/seeders/admin_seeder.go)", plural))
	return nil
}

// ScaffoldAdminModule generates Model, Resource, Controller, and Vue Index page under baseDir.
func ScaffoldAdminModule(baseDir, rawName string) ([]string, error) {
	pascal := toPascalCase(rawName)
	snake := toSnakeCase(pascal)
	pluralSnake := pluralize(snake)
	pluralPascal := pluralize(pascal)

	targets := map[string]string{
		filepath.Join(baseDir, "app", "models", snake+".go"): fmt.Sprintf(`package models

type %s struct {
	BaseModel
	Name        string `+"`gorm:\"size:120;not null\"`"+`
	Description string `+"`gorm:\"size:500;default:''\"`"+`
	IsActive    bool   `+"`gorm:\"default:true;index\"`"+`
}

func (%s) TableName() string {
	return "%s"
}
`, pascal, pascal, pluralSnake),

		filepath.Join(baseDir, "app", "http", "resources", snake+".go"): fmt.Sprintf(`package resources

import (
	"time"

	"goravel/app/models"
)

type %sResource struct {
	ID          uint      `+"`json:\"id\"`"+`
	Name        string    `+"`json:\"name\"`"+`
	Description string    `+"`json:\"description\"`"+`
	IsActive    bool      `+"`json:\"is_active\"`"+`
	CreatedAt   time.Time `+"`json:\"created_at\"`"+`
}

func New%sResource(m models.%s) %sResource {
	return %sResource{
		ID:          m.ID,
		Name:        m.Name,
		Description: m.Description,
		IsActive:    m.IsActive,
		CreatedAt:   m.CreatedAt,
	}
}
`, pascal, pascal, pascal, pascal, pascal),

		filepath.Join(baseDir, "app", "http", "controllers", "admin", snake+"_controller.go"): fmt.Sprintf(`package admin

import (
	"strings"

	contractshttp "github.com/goravel/framework/contracts/http"

	"goravel/app/database"
	"goravel/app/http/resources"
	"goravel/app/inertia"
	"goravel/app/models"
	"goravel/app/query"
)

type %sController struct{}

func New%sController() *%sController {
	return &%sController{}
}

func (c *%sController) Index(ctx contractshttp.Context) contractshttp.Response {
	search := strings.TrimSpace(ctx.Request().Query("search"))
	pageRes, err := query.Paginate(
		database.DB(),
		query.PageRequest{
			Page:    ctx.Request().QueryInt("page", 1),
			PerPage: ctx.Request().QueryInt("per_page", 15),
			Search:  search,
		},
		query.Options{
			AllowedSorts: map[string]string{"id": "id", "name": "name"},
			DefaultSort:  "id desc",
			SearchCols:   []string{"name", "description"},
		},
		resources.New%sResource,
	)
	if err != nil {
		return inertia.RedirectWithFlash(ctx, "/admin", "error", "加载列表失败")
	}
	return inertia.Render(ctx, "%s/Index", map[string]any{
		"items":   pageRes,
		"filters": map[string]any{"search": search},
	})
}

type %sPayload struct {
	Name        string `+"`json:\"name\"`"+`
	Description string `+"`json:\"description\"`"+`
	IsActive    bool   `+"`json:\"is_active\"`"+`
}

func (c *%sController) Store(ctx contractshttp.Context) contractshttp.Response {
	var payload %sPayload
	_ = ctx.Request().Bind(&payload)
	if strings.TrimSpace(payload.Name) == "" {
		return inertia.RedirectBackWithErrors(ctx, map[string]string{"name": "请输入名称"})
	}
	item := models.%s{
		Name:        strings.TrimSpace(payload.Name),
		Description: strings.TrimSpace(payload.Description),
		IsActive:    payload.IsActive,
	}
	if err := database.DB().Create(&item).Error; err != nil {
		return inertia.RedirectBackWithErrors(ctx, map[string]string{"name": "创建失败"})
	}
	return inertia.RedirectWithFlash(ctx, "/admin/%s", "success", "创建成功")
}

func (c *%sController) Update(ctx contractshttp.Context) contractshttp.Response {
	id := ctx.Request().RouteInt("id")
	var item models.%s
	if err := database.DB().First(&item, id).Error; err != nil {
		return inertia.RedirectWithFlash(ctx, "/admin/%s", "error", "记录不存在")
	}
	var payload %sPayload
	_ = ctx.Request().Bind(&payload)
	if strings.TrimSpace(payload.Name) == "" {
		return inertia.RedirectBackWithErrors(ctx, map[string]string{"name": "请输入名称"})
	}
	item.Name = strings.TrimSpace(payload.Name)
	item.Description = strings.TrimSpace(payload.Description)
	item.IsActive = payload.IsActive
	_ = database.DB().Save(&item).Error
	return inertia.RedirectWithFlash(ctx, "/admin/%s", "success", "更新成功")
}

func (c *%sController) Destroy(ctx contractshttp.Context) contractshttp.Response {
	id := ctx.Request().RouteInt("id")
	_ = database.DB().Delete(&models.%s{}, id).Error
	return inertia.RedirectWithFlash(ctx, "/admin/%s", "success", "已删除")
}
`, pascal, pascal, pascal, pascal, pascal, pascal, pluralPascal, snake, pascal, snake, pascal, pluralSnake, pascal, pascal, pluralSnake, snake, pluralSnake, pascal, pascal, pluralSnake),

		filepath.Join(baseDir, "resources", "js", "pages", pluralPascal, "Index.vue"): fmt.Sprintf(`<script setup lang="ts">
import { Head, router, useForm } from '@inertiajs/vue3'
import { Plus, Search, Trash2 } from 'lucide-vue-next'
import { ref } from 'vue'
import ModalDialog from '@/components/admin/ModalDialog.vue'
import PaginationBar from '@/components/admin/PaginationBar.vue'
import Badge from '@/components/ui/badge/Badge.vue'
import Button from '@/components/ui/button/Button.vue'
import Card from '@/components/ui/card/Card.vue'
import Input from '@/components/ui/input/Input.vue'
import Label from '@/components/ui/label/Label.vue'
import AdminLayout from '@/layouts/AdminLayout.vue'
import type { PageResult } from '@/types/inertia'

defineOptions({ layout: AdminLayout })

interface %sItem {
  id: number
  name: string
  description: string
  is_active: boolean
}

const props = defineProps<{
  items: PageResult<%sItem>
  filters: { search: string }
}>()

const search = ref(props.filters.search ?? '')
const modalOpen = ref(false)
const form = useForm({ name: '', description: '', is_active: true })

function reload(page = 1) {
  router.get('/admin/%s', { search: search.value || undefined, page }, { preserveState: true, replace: true })
}

function submit() {
  form.post('/admin/%s', {
    onSuccess: () => {
      modalOpen.value = false
      form.reset()
    },
  })
}

function remove(id: number) {
  router.delete(`+"`/admin/%s/${id}`"+`)
}
</script>

<template>
  <Head title="%s 管理" />
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold tracking-tight">%s 管理</h1>
      <Button @click="modalOpen = true"><Plus class="h-4 w-4" /> 新增</Button>
    </div>

    <Card class="p-6 space-y-4">
      <div class="flex gap-3">
        <div class="relative flex-1 max-w-sm">
          <Search class="h-4 w-4 text-muted-foreground absolute left-3 top-2.5" />
          <Input v-model="search" placeholder="搜索..." class="pl-9" @keyup.enter="reload(1)" />
        </div>
        <Button variant="secondary" @click="reload(1)">查询</Button>
      </div>

      <div class="overflow-x-auto rounded-md border">
        <table class="w-full text-sm">
          <thead class="bg-muted/50 border-b">
            <tr>
              <th class="h-10 px-4 text-left font-medium">ID</th>
              <th class="h-10 px-4 text-left font-medium">名称</th>
              <th class="h-10 px-4 text-left font-medium">状态</th>
              <th class="h-10 px-4 text-right font-medium">操作</th>
            </tr>
          </thead>
          <tbody class="divide-y">
            <tr v-for="item in items.data" :key="item.id">
              <td class="px-4 py-3 text-muted-foreground">#{{ item.id }}</td>
              <td class="px-4 py-3 font-medium">{{ item.name }}</td>
              <td class="px-4 py-3">
                <Badge :variant="item.is_active ? 'default' : 'secondary'">
                  {{ item.is_active ? '启用' : '停用' }}
                </Badge>
              </td>
              <td class="px-4 py-3 text-right">
                <Button variant="ghost" size="icon" class="text-destructive" @click="remove(item.id)">
                  <Trash2 class="h-4 w-4" />
                </Button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <PaginationBar :meta="items.meta" @change="reload" />
    </Card>
  </div>

  <ModalDialog :open="modalOpen" title="新增 %s" @close="modalOpen = false">
    <form class="space-y-4" @submit.prevent="submit">
      <div class="space-y-1.5">
        <Label for="m-name">名称</Label>
        <Input id="m-name" v-model="form.name" required />
        <p v-if="form.errors.name" class="text-xs text-destructive">{{ form.errors.name }}</p>
      </div>
      <div class="space-y-1.5">
        <Label for="m-desc">描述</Label>
        <Input id="m-desc" v-model="form.description" />
      </div>
      <div class="flex justify-end gap-2">
        <Button type="button" variant="outline" @click="modalOpen = false">取消</Button>
        <Button type="submit" :disabled="form.processing">保存</Button>
      </div>
    </form>
  </ModalDialog>
</template>
`, pascal, pascal, pluralSnake, pluralSnake, pluralSnake, pascal, pascal, pascal),
	}

	created := make([]string, 0, len(targets))
	for path, body := range targets {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			return nil, err
		}
		created = append(created, path)
	}
	return created, nil
}

func toPascalCase(s string) string {
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == '_' || r == '-' || r == ' '
	})
	var sb strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		runes := []rune(p)
		runes[0] = unicode.ToUpper(runes[0])
		sb.WriteString(string(runes))
	}
	return sb.String()
}

func toSnakeCase(s string) string {
	var sb strings.Builder
	for i, r := range s {
		if unicode.IsUpper(r) && i > 0 {
			sb.WriteByte('_')
		}
		sb.WriteRune(unicode.ToLower(r))
	}
	return sb.String()
}

func pluralize(s string) string {
	if strings.HasSuffix(s, "y") && len(s) > 1 {
		return s[:len(s)-1] + "ies"
	}
	if strings.HasSuffix(s, "s") {
		return s
	}
	return s + "s"
}
