package models

// Permission represents a directory, sidebar menu item, or action button permission.
type Permission struct {
	BaseModel
	ParentID  uint   `gorm:"default:0;index"`
	Type      string `gorm:"size:20;not null;default:menu;index"` // directory | menu | button
	Name      string `gorm:"size:80;not null"`
	Code      string `gorm:"size:120;uniqueIndex;not null"` // e.g. users.view, users.create
	Path      string `gorm:"size:200;default:''"`
	Icon      string `gorm:"size:60;default:''"`
	Sort      int    `gorm:"default:0;index"`
	IsVisible bool   `gorm:"default:true"`
}

func (Permission) TableName() string {
	return "permissions"
}
