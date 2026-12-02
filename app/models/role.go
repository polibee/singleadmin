package models

// Role represents an RBAC role that groups permissions.
type Role struct {
	BaseModel
	Name        string       `gorm:"size:80;uniqueIndex;not null"`
	Slug        string       `gorm:"size:80;uniqueIndex;not null"`
	Description string       `gorm:"size:255;default:''"`
	IsSystem    bool         `gorm:"default:false;index"`
	Permissions []Permission `gorm:"many2many:permission_role;"`
}

func (Role) TableName() string {
	return "roles"
}
