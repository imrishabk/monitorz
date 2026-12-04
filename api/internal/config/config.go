package config

import (
	"os"
)

func GetDBConnection() string {
	return os.Getenv("DB_CONNECTION")
}
