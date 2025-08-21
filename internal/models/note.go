package models

import "gorm.io/gorm"

type Note struct {
	gorm.Model
	Title    string `json:"title"`
	Body     string `json:"body"`
	FolderID uint   `json:"folderId"`
	OwnerID  uint   `json:"ownerId"`

	Folder Folder `json:"folder" gorm:"foreignKey:FolderID"`
	Owner  User   `json:"owner" gorm:"foreignKey:OwnerID"`
}
