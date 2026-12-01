package model

import "gorm.io/gorm"

type VideoTasks struct {
	gorm.Model
	UserId       uint   `gorm:"type:bigint unsigned"`
	Prompt       string `gorm:"type:text"`
	Status       string `gorm:"type:varchar(16);default:pending"`
	Progress     int    `gorm:"type:tinyint unsigned"`
	ResultUrl    string `gorm:"type:varchar(2048)"`
	ErrorMessage string `gorm:"type:text"`
	Attempts     int    `gorm:"type:int unsigned"`
}

func InitVideoTasksModel() error {
	err := DB.AutoMigrate(&VideoTasks{})
	if err != nil {
		return err
	}
	return nil
}
