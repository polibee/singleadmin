package models

// Dictionary defines a named enumeration group (e.g. "order_status", "user_type").
type Dictionary struct {
	BaseModel
	Name        string           `gorm:"size:100;not null"`
	Code        string           `gorm:"size:100;uniqueIndex;not null"`
	Description string           `gorm:"size:255;default:''"`
	Items       []DictionaryItem `gorm:"foreignKey:DictionaryID;constraint:OnDelete:CASCADE;"`
}

func (Dictionary) TableName() string {
	return "dictionaries"
}

// DictionaryItem defines a single selectable option inside a Dictionary.
type DictionaryItem struct {
	BaseModel
	DictionaryID uint   `gorm:"index;not null"`
	Label        string `gorm:"size:100;not null"`
	Value        string `gorm:"size:100;not null"`
	BadgeColor   string `gorm:"size:32;default:secondary"` // default | secondary | destructive | outline
	Sort         int    `gorm:"default:0;index"`
	IsActive     bool   `gorm:"default:true"`
}

func (DictionaryItem) TableName() string {
	return "dictionary_items"
}
