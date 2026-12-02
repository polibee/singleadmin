package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"

	appcache "goravel/app/cache"
	"goravel/app/http/resources"
	"goravel/app/models"
)

type cachedUserRBAC struct {
	Permissions []string                       `json:"permissions"`
	Menus       []resources.PermissionResource `json:"menus"`
	IsSuper     bool                           `json:"is_super"`
}

const rbacCachePrefix = "rbac:user:"

// InvalidateRBACCache clears cached permissions and menus across memory or Redis replicas.
func InvalidateRBACCache() {
	_ = appcache.Default().DeleteByPrefix(context.Background(), rbacCachePrefix)
}

// RBACService resolves user permissions, sidebar menu trees, and public settings.
type RBACService struct {
	db *gorm.DB
}

func NewRBACService(db *gorm.DB) *RBACService {
	return &RBACService{db: db}
}

// GetUserAccess returns cached permission codes and sidebar menu tree for the given user.
func (s *RBACService) GetUserAccess(user *models.User) ([]string, []resources.PermissionResource, bool) {
	if user == nil || s.db == nil {
		return []string{}, []resources.PermissionResource{}, false
	}

	cacheKey := fmt.Sprintf("%s%d", rbacCachePrefix, user.ID)
	if raw, ok := appcache.Default().Get(context.Background(), cacheKey); ok {
		var entry cachedUserRBAC
		if err := json.Unmarshal([]byte(raw), &entry); err == nil {
			return entry.Permissions, entry.Menus, entry.IsSuper
		}
	}

	var fullUser models.User
	if err := s.db.Preload("Roles.Permissions").First(&fullUser, user.ID).Error; err != nil {
		return []string{}, []resources.PermissionResource{}, false
	}

	isSuper := fullUser.IsSuperAdmin
	permSet := make(map[string]struct{})
	for _, r := range fullUser.Roles {
		if r.Slug == "super-admin" {
			isSuper = true
		}
		for _, p := range r.Permissions {
			permSet[p.Code] = struct{}{}
		}
	}

	var allPerms []models.Permission
	s.db.Order("sort asc, id asc").Find(&allPerms)

	var codes []string
	if isSuper {
		codes = []string{"*"}
	} else {
		codes = make([]string, 0, len(permSet))
		for code := range permSet {
			codes = append(codes, code)
		}
	}

	visible := make([]models.Permission, 0, len(allPerms))
	for _, p := range allPerms {
		if !p.IsVisible || p.Type == "button" {
			continue
		}
		if isSuper {
			visible = append(visible, p)
			continue
		}
		if _, ok := permSet[p.Code]; ok {
			visible = append(visible, p)
		}
	}

	menus := BuildPermissionTree(visible, 0)

	if encoded, err := json.Marshal(cachedUserRBAC{
		Permissions: codes,
		Menus:       menus,
		IsSuper:     isSuper,
	}); err == nil {
		_ = appcache.Default().Set(context.Background(), cacheKey, string(encoded), 10*time.Minute)
	}

	return codes, menus, isSuper
}

// HasPermission checks whether the user has a given permission code.
func (s *RBACService) HasPermission(user *models.User, code string) bool {
	if user == nil {
		return false
	}
	if user.IsSuperAdmin {
		return true
	}
	codes, _, isSuper := s.GetUserAccess(user)
	if isSuper {
		return true
	}
	for _, c := range codes {
		if c == "*" || c == code {
			return true
		}
	}
	return false
}

// GetPublicSettings returns a map of key -> value settings for shared frontend props.
func (s *RBACService) GetPublicSettings() map[string]string {
	out := make(map[string]string)
	if s.db == nil {
		return out
	}
	var list []models.Setting
	if err := s.db.Find(&list).Error; err != nil {
		return out
	}
	for _, item := range list {
		out[item.Key] = item.Value
	}
	return out
}

// BuildPermissionTree converts a flat sorted slice of Permission rows into a nested tree.
func BuildPermissionTree(items []models.Permission, parentID uint) []resources.PermissionResource {
	nodes := make([]resources.PermissionResource, 0)
	for _, item := range items {
		if item.ParentID != parentID {
			continue
		}
		node := resources.NewPermissionResource(item)
		children := BuildPermissionTree(items, item.ID)
		if len(children) > 0 {
			node.Children = children
		}
		nodes = append(nodes, node)
	}
	return nodes
}
