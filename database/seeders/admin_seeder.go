package seeders

import (
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"goravel/app/models"
)

// AdminInitConfig holds the initial super administrator credentials from .env.
type AdminInitConfig struct {
	Name     string
	Email    string
	Password string
}

// SeedDefaultAdmin runs idempotent RBAC, settings, and super admin seeding.
func SeedDefaultAdmin(db *gorm.DB, cfg AdminInitConfig) error {
	if err := seedPermissions(db); err != nil {
		return err
	}
	superRole, err := seedRoles(db)
	if err != nil {
		return err
	}
	if err := seedSettings(db); err != nil {
		return err
	}
	if err := seedDictionaries(db); err != nil {
		return err
	}
	if err := seedWelcomeAnnouncement(db); err != nil {
		return err
	}
	if err := seedScheduledTasks(db); err != nil {
		return err
	}

	var count int64
	if err := db.Model(&models.User{}).Count(&count).Error; err != nil {
		return fmt.Errorf("count users: %w", err)
	}
	if count > 0 {
		return nil
	}

	email := strings.TrimSpace(strings.ToLower(cfg.Email))
	if email == "" {
		email = "admin@example.com"
	}
	name := strings.TrimSpace(cfg.Name)
	if name == "" {
		name = "Super Admin"
	}
	password := cfg.Password
	if password == "" {
		password = "password"
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash initial admin password: %w", err)
	}

	admin := models.User{
		Name:         name,
		Email:        email,
		Password:     string(hash),
		IsActive:     true,
		IsSuperAdmin: true,
		Roles:        []models.Role{superRole},
	}
	if err := db.Create(&admin).Error; err != nil {
		return fmt.Errorf("create initial super admin: %w", err)
	}
	return nil
}

func seedPermissions(db *gorm.DB) error {
	upsert := func(p models.Permission) (models.Permission, error) {
		var existing models.Permission
		err := db.Where("code = ?", p.Code).First(&existing).Error
		if err == nil {
			return existing, nil
		}
		if err := db.Create(&p).Error; err != nil {
			return models.Permission{}, err
		}
		return p, nil
	}

	// Top-level menus
	if _, err := upsert(models.Permission{
		Type: "menu", Name: "工作台", Code: "dashboard.view", Path: "/admin", Icon: "LayoutDashboard", Sort: 10, IsVisible: true,
	}); err != nil {
		return err
	}

	usersMenu, err := upsert(models.Permission{
		Type: "menu", Name: "用户管理", Code: "users.view", Path: "/admin/users", Icon: "Users", Sort: 20, IsVisible: true,
	})
	if err != nil {
		return err
	}
	for i, child := range []models.Permission{
		{ParentID: usersMenu.ID, Type: "button", Name: "新增用户", Code: "users.create", Sort: 1, IsVisible: false},
		{ParentID: usersMenu.ID, Type: "button", Name: "编辑用户", Code: "users.update", Sort: 2, IsVisible: false},
		{ParentID: usersMenu.ID, Type: "button", Name: "删除用户", Code: "users.delete", Sort: 3, IsVisible: false},
	} {
		child.Sort = i + 1
		if _, err := upsert(child); err != nil {
			return err
		}
	}

	rolesMenu, err := upsert(models.Permission{
		Type: "menu", Name: "角色管理", Code: "roles.view", Path: "/admin/roles", Icon: "Shield", Sort: 30, IsVisible: true,
	})
	if err != nil {
		return err
	}
	for i, child := range []models.Permission{
		{ParentID: rolesMenu.ID, Type: "button", Name: "新增角色", Code: "roles.create", IsVisible: false},
		{ParentID: rolesMenu.ID, Type: "button", Name: "编辑角色", Code: "roles.update", IsVisible: false},
		{ParentID: rolesMenu.ID, Type: "button", Name: "删除角色", Code: "roles.delete", IsVisible: false},
	} {
		child.Sort = i + 1
		if _, err := upsert(child); err != nil {
			return err
		}
	}

	menusMenu, err := upsert(models.Permission{
		Type: "menu", Name: "菜单权限", Code: "menus.view", Path: "/admin/menus", Icon: "ListTree", Sort: 40, IsVisible: true,
	})
	if err != nil {
		return err
	}
	for i, child := range []models.Permission{
		{ParentID: menusMenu.ID, Type: "button", Name: "新增菜单", Code: "menus.create", IsVisible: false},
		{ParentID: menusMenu.ID, Type: "button", Name: "编辑菜单", Code: "menus.update", IsVisible: false},
		{ParentID: menusMenu.ID, Type: "button", Name: "删除菜单", Code: "menus.delete", IsVisible: false},
	} {
		child.Sort = i + 1
		if _, err := upsert(child); err != nil {
			return err
		}
	}

	systemDir, err := upsert(models.Permission{
		Type: "directory", Name: "系统管理", Code: "system.dir", Path: "", Icon: "FolderCog", Sort: 50, IsVisible: true,
	})
	if err != nil {
		return err
	}

	dictMenu, err := upsert(models.Permission{
		ParentID: systemDir.ID, Type: "menu", Name: "数据字典", Code: "dictionaries.view", Path: "/admin/dictionaries", Icon: "BookOpen", Sort: 10, IsVisible: true,
	})
	if err != nil {
		return err
	}
	for i, child := range []models.Permission{
		{ParentID: dictMenu.ID, Type: "button", Name: "管理字典", Code: "dictionaries.manage", IsVisible: false},
	} {
		child.Sort = i + 1
		if _, err := upsert(child); err != nil {
			return err
		}
	}

	annMenu, err := upsert(models.Permission{
		ParentID: systemDir.ID, Type: "menu", Name: "站内公告", Code: "announcements.view", Path: "/admin/announcements", Icon: "Bell", Sort: 20, IsVisible: true,
	})
	if err != nil {
		return err
	}
	if _, err := upsert(models.Permission{
		ParentID: annMenu.ID, Type: "button", Name: "管理公告", Code: "announcements.manage", Sort: 1, IsVisible: false,
	}); err != nil {
		return err
	}

	settingsMenu, err := upsert(models.Permission{
		ParentID: systemDir.ID, Type: "menu", Name: "系统设置", Code: "settings.view", Path: "/admin/settings", Icon: "Settings", Sort: 30, IsVisible: true,
	})
	if err != nil {
		return err
	}
	if _, err := upsert(models.Permission{
		ParentID: settingsMenu.ID, Type: "button", Name: "修改系统设置", Code: "settings.update", Sort: 1, IsVisible: false,
	}); err != nil {
		return err
	}

	if _, err := upsert(models.Permission{
		ParentID: systemDir.ID, Type: "menu", Name: "操作日志", Code: "audit_logs.view", Path: "/admin/audit-logs", Icon: "FileText", Sort: 40, IsVisible: true,
	}); err != nil {
		return err
	}

	if _, err := upsert(models.Permission{
		ParentID: systemDir.ID, Type: "menu", Name: "登录日志", Code: "login_logs.view", Path: "/admin/login-logs", Icon: "History", Sort: 50, IsVisible: true,
	}); err != nil {
		return err
	}

	cronMenu, err := upsert(models.Permission{
		ParentID: systemDir.ID, Type: "menu", Name: "定时任务", Code: "cron_jobs.view", Path: "/admin/cron-jobs", Icon: "Clock", Sort: 60, IsVisible: true,
	})
	if err != nil {
		return err
	}
	if _, err := upsert(models.Permission{
		ParentID: cronMenu.ID, Type: "button", Name: "管理定时任务", Code: "cron_jobs.manage", Sort: 1, IsVisible: false,
	}); err != nil {
		return err
	}

	// Ensure existing flat installations nest system menus under systemDir cleanly.
	db.Model(&models.Permission{}).
		Where("code IN ? AND parent_id = 0", []string{"settings.view", "audit_logs.view"}).
		Update("parent_id", systemDir.ID)

	mediaMenu, err := upsert(models.Permission{
		Type: "menu", Name: "媒体库", Code: "media.view", Path: "/admin/media", Icon: "Image", Sort: 65, IsVisible: true,
	})
	if err != nil {
		return err
	}
	if _, err := upsert(models.Permission{
		ParentID: mediaMenu.ID, Type: "button", Name: "删除媒体文件", Code: "media.delete", Sort: 1, IsVisible: false,
	}); err != nil {
		return err
	}

	if _, err := upsert(models.Permission{
		Type: "menu", Name: "个人中心", Code: "profile.view", Path: "/admin/profile", Icon: "UserCircle", Sort: 70, IsVisible: true,
	}); err != nil {
		return err
	}

	return nil
}

func seedRoles(db *gorm.DB) (models.Role, error) {
	var allPerms []models.Permission
	if err := db.Find(&allPerms).Error; err != nil {
		return models.Role{}, err
	}

	var superRole models.Role
	if err := db.Where("slug = ?", "super-admin").First(&superRole).Error; err != nil {
		superRole = models.Role{
			Name:        "超级管理员",
			Slug:        "super-admin",
			Description: "拥有系统全部权限，不可删除",
			IsSystem:    true,
			Permissions: allPerms,
		}
		if err := db.Create(&superRole).Error; err != nil {
			return models.Role{}, err
		}
	}

	var operatorRole models.Role
	if err := db.Where("slug = ?", "operator").First(&operatorRole).Error; err != nil {
		var basicPerms []models.Permission
		db.Where("code IN ?", []string{"dashboard.view", "users.view", "profile.view"}).Find(&basicPerms)
		operatorRole = models.Role{
			Name:        "普通管理员",
			Slug:        "operator",
			Description: "可查看工作台与用户列表",
			IsSystem:    false,
			Permissions: basicPerms,
		}
		if err := db.Create(&operatorRole).Error; err != nil {
			return models.Role{}, err
		}
	}

	return superRole, nil
}

func seedSettings(db *gorm.DB) error {
	defaults := []models.Setting{
		{Group: "general", Key: "site_name", Label: "站点名称", Value: "Go SingleAdmin", Type: "string"},
		{Group: "general", Key: "site_description", Label: "站点描述", Value: "基于 Goravel + Inertia + shadcn-vue 的开箱即用后台面板", Type: "text"},
		{Group: "general", Key: "site_footer", Label: "页脚版权", Value: "Powered by Go SingleAdmin", Type: "string"},
		{Group: "security", Key: "login_rate_limit", Label: "登录频率限制（次/分钟）", Value: "10", Type: "string"},
	}
	for _, s := range defaults {
		var existing models.Setting
		if err := db.Where(map[string]any{"key": s.Key}).First(&existing).Error; err != nil {
			if err := db.Create(&s).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func seedDictionaries(db *gorm.DB) error {
	var existing models.Dictionary
	if err := db.Where("code = ?", "user_status").First(&existing).Error; err != nil {
		dict := models.Dictionary{
			Name:        "用户状态",
			Code:        "user_status",
			Description: "后台管理员账号状态枚举",
			Items: []models.DictionaryItem{
				{Label: "启用", Value: "active", BadgeColor: "default", Sort: 1, IsActive: true},
				{Label: "禁用", Value: "inactive", BadgeColor: "destructive", Sort: 2, IsActive: true},
			},
		}
		if err := db.Create(&dict).Error; err != nil {
			return err
		}
	}

	var annDict models.Dictionary
	if err := db.Where("code = ?", "announcement_level").First(&annDict).Error; err != nil {
		dict := models.Dictionary{
			Name:        "公告级别",
			Code:        "announcement_level",
			Description: "站内通知与公告重要等级",
			Items: []models.DictionaryItem{
				{Label: "普通通知", Value: "info", BadgeColor: "secondary", Sort: 1, IsActive: true},
				{Label: "更新喜讯", Value: "success", BadgeColor: "default", Sort: 2, IsActive: true},
				{Label: "重要警告", Value: "warning", BadgeColor: "destructive", Sort: 3, IsActive: true},
			},
		}
		if err := db.Create(&dict).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedWelcomeAnnouncement(db *gorm.DB) error {
	var count int64
	if err := db.Model(&models.Announcement{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	now := time.Now()
	return db.Create(&models.Announcement{
		Title:       "欢迎使用 Go SingleAdmin",
		Content:     "系统已完成初始化：支持多级目录侧边栏、数据字典、回收站恢复、站内通知、登录日志、定时任务与 2FA 双因素认证。",
		Level:       "success",
		IsPublished: true,
		PublishedAt: &now,
	}).Error
}

func seedScheduledTasks(db *gorm.DB) error {
	var count int64
	if err := db.Model(&models.ScheduledTask{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	defaults := []models.ScheduledTask{
		{
			Name:        "清理 30 天前审计日志",
			Command:     "cleanup_audit_logs",
			CronExpr:    "0 3 * * *",
			Description: "每天凌晨 03:00 自动清理超过 30 天的历史操作审计日志",
			IsActive:    true,
			LastStatus:  "idle",
		},
		{
			Name:        "清理 30 天前登录日志",
			Command:     "cleanup_login_logs",
			CronExpr:    "30 3 * * *",
			Description: "每天凌晨 03:30 自动清理超过 30 天的历史登录日志",
			IsActive:    true,
			LastStatus:  "idle",
		},
		{
			Name:        "数据库健康巡检",
			Command:     "health_ping",
			CronExpr:    "*/30 * * * *",
			Description: "每 30 分钟检测一次数据库连接健康状态",
			IsActive:    false,
			LastStatus:  "idle",
		},
	}
	return db.Create(&defaults).Error
}
