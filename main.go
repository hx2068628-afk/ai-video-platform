package main

import (
	"ai-video-platform/model"
	"ai-video-platform/router"
	"fmt"
)

func main() {
	model.InitModel()
	sqlDB, _ := model.DB.DB()
	defer sqlDB.Close()
	if err := model.InitUserModel(); err != nil {
		fmt.Printf("数据库初始化user表有问题：%v", err)
	}
	if err := model.InitVideoTasksModel(); err != nil {
		fmt.Printf("数据库初始化VideoTasks表有问题：%v", err)
	}
	router.Router()
}
