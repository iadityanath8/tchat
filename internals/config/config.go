package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port         string
	LogLevel     string
	DBPATH       string
	MaxClients   int
	MAXFRAMESIZE int
	PERSECLIMIT  int
	BANDURATION  int
}

var Cfg *Config

func getEnv(key, defaultVal string) string {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	return val
}

func getEnvInt(key string, defaultVal int) int {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	var num int
	_, err := fmt.Sscanf(val, "%d", &num)
	if err != nil {
		log.Printf("invalid int for %s, using default", key)
		return defaultVal
	}
	return num
}

func Load(envPath string) {
	godotenv.Load(envPath)

	Cfg = &Config{
		Port:         getEnv("PORT", "8080"),
		MaxClients:   getEnvInt("MAXCLIENTS", 1001),
		LogLevel:     getEnv("LOGLEVEL", "info"),
		MAXFRAMESIZE: getEnvInt("MAXFRAMESIZE", 102131),
		PERSECLIMIT:  getEnvInt("PERSECLIMIT", 9),
		BANDURATION:  getEnvInt("BANDURATION", 9),
		DBPATH:       getEnv("DBPATH", "chat.db"),
	}
}
