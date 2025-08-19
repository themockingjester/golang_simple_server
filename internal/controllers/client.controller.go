package controller

import (
	config "golang_ss/configs"
	"golang_ss/internal/constants"
	service "golang_ss/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateClient(appConfig *config.AppConfig, appDIContainer *config.AppDIContainer) gin.HandlerFunc {
	return func(context *gin.Context) {
		var body constants.CreateClientParams
		if err := context.ShouldBindJSON(&body); err != nil {
			context.JSON(400, gin.H{"error": err.Error()})
			return
		}

		_, clientData, resErr := service.AddClient(appConfig, appDIContainer, &body)
		if resErr != nil {
			context.JSON(400, gin.H{"error": resErr.Error()})
			return
		}
		context.JSON(http.StatusAccepted, gin.H{
			"id": clientData.ID,
		})
	}

}

func GetAllClients(appConfig *config.AppConfig, appDIContainer *config.AppDIContainer) gin.HandlerFunc {
	return func(context *gin.Context) {

		response, resErr := service.GetAllClients(appConfig, appDIContainer)
		if resErr != nil {
			context.JSON(400, gin.H{"error": resErr.Error()})
			return
		}
		context.JSON(http.StatusAccepted, gin.H{
			"result": response,
		})
	}

}

func GetSpecificClients(appConfig *config.AppConfig, appDIContainer *config.AppDIContainer) gin.HandlerFunc {
	return func(context *gin.Context) {
		var body constants.GetSpecificClientParams

		if err := context.ShouldBindQuery(&body); err != nil {
			context.JSON(400, gin.H{"error": err.Error()})
			return
		}
		response, resErr := service.GetSpecificClients(appConfig, appDIContainer, &body)
		if resErr != nil {
			context.JSON(400, gin.H{"error": resErr.Error()})
			return
		}
		context.JSON(http.StatusAccepted, gin.H{
			"result": response,
		})
	}

}

func UpdateClient(appConfig *config.AppConfig, appDIContainer *config.AppDIContainer) gin.HandlerFunc {
	return func(context *gin.Context) {

		var params constants.UpdateClientUsingParams

		// Bind from URI (path params)
		if err := context.ShouldBindUri(&params); err != nil {
			context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var body constants.DataToUpdateFromParam

		if err := context.ShouldBindJSON(&body); err != nil {
			context.JSON(400, gin.H{"error": err.Error()})
			return
		}
		response, resErr := service.UpdateClient(appConfig, appDIContainer, &params, &body)
		if resErr != nil {
			context.JSON(400, gin.H{"error": resErr.Error()})
			return
		}
		context.JSON(http.StatusAccepted, gin.H{
			"result": response,
		})
	}

}

func DeleteClient(appConfig *config.AppConfig, appDIContainer *config.AppDIContainer) gin.HandlerFunc {
	return func(context *gin.Context) {

		var params constants.DeleteClientUsingParam

		// Bind from URI (path params)
		if err := context.ShouldBindUri(&params); err != nil {
			context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		resErr := service.DeleteClient(appConfig, appDIContainer, &params)
		if resErr != nil {
			context.JSON(400, gin.H{"error": resErr.Error()})
			return
		}
		context.JSON(http.StatusAccepted, gin.H{
			"result": "Success",
		})
	}

}
