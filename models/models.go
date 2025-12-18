package models

import (
	"time"

	"gorm.io/gorm"
)

type Page struct {
	ID        string         `gorm:"primaryKey" json:"id"`
	Title     string         `gorm:"default:'Untitled'" json:"title"`
	Icon      string         `json:"icon"`
	Cover     string         `json:"cover"`
	Type      string         `gorm:"default:'document'" json:"type"` // document, database
	ParentID  *string        `json:"parentId"`
	Order     int            `json:"order"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Relation
	Blocks     []Block    `gorm:"foreignKey:PageID" json:"blocks,omitempty"`
	Properties []Property `gorm:"foreignKey:PageID" json:"properties,omitempty"`
	Items      []Page     `gorm:"foreignKey:ParentID" json:"items,omitempty"` // For database entries
}

type Property struct {
	ID        string         `gorm:"primaryKey" json:"id"`
	PageID    string         `gorm:"index" json:"pageId"`
	Name      string         `json:"name"`
	Type      string         `json:"type"`    // text, number, select, date, checkbox
	Options   string         `json:"options"` // JSON string for select options
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type PropertyValue struct {
	ID         string         `gorm:"primaryKey" json:"id"`
	PageID     string         `gorm:"index" json:"pageId"`     // The entry page
	PropertyID string         `gorm:"index" json:"propertyId"` // The column
	Value      string         `json:"value"`                   // Raw value as string
	CreatedAt  time.Time      `json:"createdAt"`
	UpdatedAt  time.Time      `json:"updatedAt"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

type Block struct {
	ID        string         `gorm:"primaryKey" json:"id"`
	PageID    string         `gorm:"index" json:"pageId"`
	Type      string         `json:"type"` // paragraph, heading1, heading2, heading3, todo, bulleted-list, image, code, etc.
	Content   string         `json:"content"`
	Order     int            `json:"order"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type Template struct {
	ID          string         `gorm:"primaryKey" json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Icon        string         `json:"icon"`
	Type        string         `json:"type"`    // document, database
	Content     string         `json:"content"` // JSON structure of the template
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}
