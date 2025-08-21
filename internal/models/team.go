package models

import "gorm.io/gorm"

type Team struct {
	gorm.Model
	TeamName string `json:"teamName"`
	OwnerID  uint   `json:"ownerId"`

	Owner    User   `json:"owner" gorm:"foreignKey:OwnerID"`
	Managers []User `json:"managers" gorm:"many2many:team_managers"`
	Members  []User `json:"members" gorm:"many2many:team_members"`
}
