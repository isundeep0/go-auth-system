package config

import (
	"log"

	"gopkg.in/ini.v1"
)

var (
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string
)

func LoadConfig() {

	cfg, err := ini.Load("config.ini")
	if err != nil {
		log.Fatal("Failed to load config.ini:", err)
	}

	section := cfg.Section("database")

	DBHost = section.Key("host").String()
	DBPort = section.Key("port").String()
	DBUser = section.Key("user").String()
	DBPassword = section.Key("password").String()
	DBName = section.Key("dbname").String()
	DBSSLMode = section.Key("sslmode").String()
}
