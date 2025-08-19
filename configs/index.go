package config

import (
	"sync"

	"gorm.io/gorm"
)

type ClientServer struct {
	ID      string `yaml:"id"`
	URL     string `yaml:"url"`
	GrpcUrl string `yaml:"grpcUrl"`
}

// Define the config struct
type AppConfig struct {
	WaitGroup *sync.WaitGroup

	Server struct {
		Port        int    `yaml:"port"`
		Environment string `yaml:"environment"`
		ServeClient bool   `yaml:"serveClient"`
		ServeServer bool   `yaml:"serveServer"`
		GrpcPort    int    `yaml:"grpcPort"`
	} `yaml:"server"`

	Database struct {
		Host         string `yaml:"host"`
		Port         int    `yaml:"port"`
		User         string `yaml:"user"`
		Password     string `yaml:"password"`
		Type         string `yaml:"type"`
		DatabaseName string `yaml:"databaseName"`
	} `yaml:"database"`
}

type AppDIContainer struct {
	Database struct {
		DB *gorm.DB
	}
	ShuttingDown bool
}
