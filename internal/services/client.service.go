package service

import (
	config "golang_ss/configs"
	"golang_ss/internal/constants"
	"golang_ss/internal/models"
	"golang_ss/internal/utils/common_utils"

	"gorm.io/gorm"
)

func AddClient(appConfig *config.AppConfig, appDIContainer *config.AppDIContainer, body *constants.CreateClientParams) (*gorm.DB, models.Client, error) {

	creatableClient := models.Client{Name: body.Name, ID: common_utils.GenerateUUIDV4()}

	result := appDIContainer.Database.DB.Create(&creatableClient) // pass pointer of data to Create
	return result, creatableClient, nil
}

func GetAllClients(appConfig *config.AppConfig, appDIContainer *config.AppDIContainer) ([]models.Client, error) {
	var clients []models.Client
	result := appDIContainer.Database.DB.Find(&clients) // pass pointer of data to Create
	return clients, result.Error
}

func GetSpecificClients(appConfig *config.AppConfig, appDIContainer *config.AppDIContainer, params *constants.GetSpecificClientParams) ([]models.Client, error) {
	var clients []models.Client
	result := appDIContainer.Database.DB.Find(&clients, params) // pass pointer of data to Create
	return clients, result.Error
}

func UpdateClient(appConfig *config.AppConfig, appDIContainer *config.AppDIContainer, params *constants.UpdateClientUsingParams, dataToUpdate *constants.DataToUpdateFromParam) (models.Client, error) {
	var client models.Client

	// First find the client by ID (assuming params.ID is available)
	if err := appDIContainer.Database.DB.First(&client, "id = ?", params.ID).Error; err != nil {
		return client, err
	}

	// Update fields
	result := appDIContainer.Database.DB.Model(&client).Updates(dataToUpdate)
	return client, result.Error
}

func DeleteClient(appConfig *config.AppConfig, appDIContainer *config.AppDIContainer, params *constants.DeleteClientUsingParam) error {
	ids := []string{params.ID} // assuming ID is string
	result := appDIContainer.Database.DB.Delete(&models.Client{}, ids)
	return result.Error
}
