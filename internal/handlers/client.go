package handlers

import (
	config "golang_ss/configs"
	controller "golang_ss/internal/controllers"

	"github.com/gin-gonic/gin"
)

func ClientRoutes(router *gin.RouterGroup, appConfig *config.AppConfig, appDIContainer *config.AppDIContainer) {
	router.POST("/create", controller.CreateClient(appConfig, appDIContainer))
	router.GET("/all", controller.GetAllClients(appConfig, appDIContainer))
	router.GET("/specific", controller.GetSpecificClients(appConfig, appDIContainer))
	router.PUT("/:id", controller.UpdateClient(appConfig, appDIContainer))
	router.DELETE("/:id", controller.DeleteClient(appConfig, appDIContainer))

}
