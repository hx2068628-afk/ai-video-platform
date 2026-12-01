package model

import (
	"fmt"
	"log"

	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Database struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Dbname   string `mapstructure:"dbname"`
	Charset  string `mapstructure:"charset"`
}

var DB *gorm.DB

func InitModel() {
	database := Database{}
	viper.SetConfigFile("config/config.yaml")
	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("viper读取配置出问题：%v", err)
	}
	if err := viper.UnmarshalKey("database", &database); err != nil {
		log.Fatalf("viper解析字段出问题：%v", err)
	}
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local", database.User, database.Password, database.Host, database.Port, database.Dbname, database.Charset)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("数据库初始化出现问题：%v", err)
	}
	DB = db
	sqldb, err := DB.DB()
	if err != nil {
		log.Fatal(err)
	}
	if err := sqldb.Ping(); err != nil {
		log.Fatal(err)
	}
}
