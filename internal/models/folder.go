package models

import "gorm.io/gorm"

type Folder struct {
	gorm.Model
	Name    string `json:"name"`
	OwnerID uint   `json:"ownerId"`

	Owner User   `json:"owner" gorm:"foreignKey:OwnerID"`
	Notes []Note `json:"notes"`
}
