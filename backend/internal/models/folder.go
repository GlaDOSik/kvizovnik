package models

import (
	"time"

	"gorm.io/gorm"
)

type Folder struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deletedAt"`

	Name     string   `gorm:"not null" json:"name"`
	ParentID *uint    `gorm:"index" json:"parentID"`
	Parent   *Folder  `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
	Children []Folder `gorm:"foreignKey:ParentID" json:"children,omitempty"`
	Medias   []Media  `gorm:"foreignKey:FolderID" json:"medias,omitempty"`
}

type Media struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deletedAt"`

	FolderID uint   `gorm:"not null;index" json:"folderID"`
	Folder   Folder `gorm:"foreignKey:FolderID" json:"folder,omitempty"`
	Name     string `gorm:"not null" json:"name"`
	Type     string `gorm:"not null" json:"type"` // "image" or "sound"
	Path     string `gorm:"not null" json:"path"`
}
