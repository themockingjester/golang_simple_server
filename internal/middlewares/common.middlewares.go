package middlewares

import (
	config "golang_ss/configs"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CheckServingAbility(appDIContainer *config.AppDIContainer, appConfig *config.AppConfig) gin.HandlerFunc {
	return func(c *gin.Context) {

		if appConfig.Server.ServeServer {
			// Process the request
			c.Next()
		} else {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"message": "Server is not available to server request",
			})
			c.Abort() // Prevents the request from continuing
			return

		}

	}
}

func CheckClientServingAbility(appDIContainer *config.AppDIContainer, appConfig *config.AppConfig) gin.HandlerFunc {
	return func(c *gin.Context) {

		if appConfig.Server.ServeClient {
			// Process the request
			c.Next()
		} else {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"message": "Server is not available to serve client's requests",
			})
			c.Abort() // Prevents the request from continuing
			return

		}

	}
}

func CheckMessageCreationAllowedUsingServer(appDIContainer *config.AppDIContainer, appConfig *config.AppConfig) gin.HandlerFunc {
	return func(c *gin.Context) {

		if appConfig.Server.ServeServer {
			// Process the request
			c.Next()
		} else {
			c.JSON(http.StatusForbidden, gin.H{
				"message": "Message creation is not allowed",
			})
			c.Abort() // Prevents the request from continuing
			return

		}

	}
}

func ApplyWaitGroup(appConfig *config.AppConfig, appDIContainer *config.AppDIContainer) gin.HandlerFunc {
	return func(c *gin.Context) {

		appConfig.WaitGroup.Add(1) // Increase WaitGroup counter at the beginning

		// Ensure Done is called once request is completed (whether success or failure)
		defer appConfig.WaitGroup.Done()

		c.Next() // Process request
	}
}
