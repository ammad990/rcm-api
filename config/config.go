package config

import (
	"os"
)

type Config struct {
	ServerAddress string
	DBUser        string
	DBPassword    string
	DBName        string
	DBHost        string
	DBPort        string
	AppPort       string
	GrpcPort      string
	CertFile      string
	KeyFile       string
}

func LoadConfig() Config {
	return Config{
		ServerAddress: os.Getenv("SERVER_ADDRESS"),
		DBUser:        os.Getenv("DB_USER"),
		DBPassword:    os.Getenv("DB_PASSWORD"),
		DBName:        os.Getenv("DB_NAME"),
		DBHost:        os.Getenv("DB_HOST"),
		DBPort:        os.Getenv("DB_PORT"),
		AppPort:       os.Getenv("APP_PORT"),
		GrpcPort:      os.Getenv("GRPC_PORT"),
		CertFile:      os.Getenv("CERT_FILE"),
		KeyFile:       os.Getenv("KEY_FILE"),
	}
}
