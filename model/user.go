package model

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Username     string `gorm:"type:varchar(32);uniqueIndex"`
	PasswordHash string `gorm:"type:varchar(255)"`
}

func InitUserModel() error {
	err := DB.AutoMigrate(&User{})
	if err != nil {
		return err
	}
	return nil
}
