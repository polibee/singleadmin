package resources

import (
	"time"

	"goravel/app/models"
)

type PermissionResource struct {
	ID        uint                 `json:"id"`
	ParentID  uint                 `json:"parent_id"`
	Type      string               `json:"type"`
	Name      string               `json:"name"`
	Code      string               `json:"code"`
	Path      string               `json:"path"`
	Icon      string               `json:"icon"`
	Sort      int                  `json:"sort"`
	IsVisible bool                 `json:"is_visible"`
	Children  []PermissionResource `json:"children,omitempty"`
}

func NewPermissionResource(p models.Permission) PermissionResource {
	return PermissionResource{
		ID:        p.ID,
		ParentID:  p.ParentID,
		Type:      p.Type,
		Name:      p.Name,
		Code:      p.Code,
		Path:      p.Path,
		Icon:      p.Icon,
		Sort:      p.Sort,
		IsVisible: p.IsVisible,
	}
}

type RoleResource struct {
	ID            uint      `json:"id"`
	Name          string    `json:"name"`
	Slug          string    `json:"slug"`
	Description   string    `json:"description"`
	IsSystem      bool      `json:"is_system"`
	PermissionIDs []uint    `json:"permission_ids"`
	CreatedAt     time.Time `json:"created_at"`
}

func NewRoleResource(r models.Role) RoleResource {
	permIDs := make([]uint, 0, len(r.Permissions))
	for _, p := range r.Permissions {
		permIDs = append(permIDs, p.ID)
	}
	return RoleResource{
		ID:            r.ID,
		Name:          r.Name,
		Slug:          r.Slug,
		Description:   r.Description,
		IsSystem:      r.IsSystem,
		PermissionIDs: permIDs,
		CreatedAt:     r.CreatedAt,
	}
}

type SettingResource struct {
	ID    uint   `json:"id"`
	Group string `json:"group"`
	Key   string `json:"key"`
	Label string `json:"label"`
	Value string `json:"value"`
	Type  string `json:"type"`
}

func NewSettingResource(s models.Setting) SettingResource {
	return SettingResource{
		ID:    s.ID,
		Group: s.Group,
		Key:   s.Key,
		Label: s.Label,
		Value: s.Value,
		Type:  s.Type,
	}
}

type AuditLogResource struct {
	ID         uint      `json:"id"`
	UserID     uint      `json:"user_id"`
	UserName   string    `json:"user_name"`
	UserEmail  string    `json:"user_email"`
	Method     string    `json:"method"`
	Path       string    `json:"path"`
	IP         string    `json:"ip"`
	StatusCode int       `json:"status_code"`
	DurationMs int64     `json:"duration_ms"`
	Payload    string    `json:"payload"`
	CreatedAt  time.Time `json:"created_at"`
}

func NewAuditLogResource(a models.AuditLog) AuditLogResource {
	userName := "系统/访客"
	userEmail := ""
	if a.User != nil {
		userName = a.User.Name
		userEmail = a.User.Email
	}
	return AuditLogResource{
		ID:         a.ID,
		UserID:     a.UserID,
		UserName:   userName,
		UserEmail:  userEmail,
		Method:     a.Method,
		Path:       a.Path,
		IP:         a.IP,
		StatusCode: a.StatusCode,
		DurationMs: a.DurationMs,
		Payload:    a.Payload,
		CreatedAt:  a.CreatedAt,
	}
}
