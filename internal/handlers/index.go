package handlers

import (
	config "golang_ss/configs"
	"golang_ss/internal/middlewares"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(server *gin.Engine, appConfig *config.AppConfig, appDIContainer *config.AppDIContainer) {

	clientRoutes := server.Group("/client")
	clientRoutes.Use(middlewares.ApplyWaitGroup(appConfig, appDIContainer))

	ClientRoutes(clientRoutes, appConfig, appDIContainer)

}
