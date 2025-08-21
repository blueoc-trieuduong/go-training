package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Username     string `json:"username"`
	Email        string `json:"email" gorm:"unique"`
	PasswordHash string `json:"-"`
	Role         string `json:"role"` // "manager" or "member"
}
