package server_setup

import (
	config "golang_ss/configs"
	"golang_ss/internal/models"
	database_utils "golang_ss/internal/utils/database_utils"
)

func SetupServer(appDIContainer *config.AppDIContainer, appConfig *config.AppConfig) {
	// Server setup related tasks

	db := database_utils.ConnectToDatabase(appConfig)
	appDIContainer.Database.DB = db

	database_utils.AutoMigrate(db, &models.Client{})
}
