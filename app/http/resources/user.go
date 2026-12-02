package resources

import (
	"time"

	"goravel/app/models"
)

// RoleSummary is a compact role representation embedded in UserResource.
type RoleSummary struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// UserResource is the sanitized DTO exposed to Inertia frontend pages.
// Sensitive fields like Password are never included.
type UserResource struct {
	ID           uint          `json:"id"`
	Name         string        `json:"name"`
	Email        string        `json:"email"`
	Avatar       string        `json:"avatar"`
	IsActive         bool          `json:"is_active"`
	IsSuperAdmin     bool          `json:"is_super_admin"`
	TwoFactorEnabled bool          `json:"two_factor_enabled"`
	LastLoginAt      *time.Time    `json:"last_login_at"`
	CreatedAt    time.Time     `json:"created_at"`
	Roles        []RoleSummary `json:"roles"`
	RoleIDs      []uint        `json:"role_ids"`
}

// NewUserResource transforms a GORM User model into a safe frontend DTO.
func NewUserResource(u models.User) UserResource {
	roles := make([]RoleSummary, 0, len(u.Roles))
	roleIDs := make([]uint, 0, len(u.Roles))
	for _, r := range u.Roles {
		roles = append(roles, RoleSummary{ID: r.ID, Name: r.Name, Slug: r.Slug})
		roleIDs = append(roleIDs, r.ID)
	}
	return UserResource{
		ID:           u.ID,
		Name:         u.Name,
		Email:        u.Email,
		Avatar:       u.Avatar,
		IsActive:         u.IsActive,
		IsSuperAdmin:     u.IsSuperAdmin,
		TwoFactorEnabled: u.TwoFactorEnabled,
		LastLoginAt:      u.LastLoginAt,
		CreatedAt:    u.CreatedAt,
		Roles:        roles,
		RoleIDs:      roleIDs,
	}
}
