package main

import (
	"fmt"
	config "golang_ss/configs"
	"golang_ss/internal/handlers"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"golang_ss/internal/utils/server_setup"

	"github.com/gin-gonic/gin"
)

var AppConfig config.AppConfig
var AppDIContainer config.AppDIContainer

func main() {
	appWaitGroup := sync.WaitGroup{}
	AppConfig = config.AppConfig{
		WaitGroup: &appWaitGroup,
	}

	AppDIContainer = config.AppDIContainer{}
	AppDIContainer.ShuttingDown = false
	config.LoadConfig(&AppConfig)
	server_setup.SetupServer(&AppDIContainer, &AppConfig)

	go listenForShutDown()
	startRESTServer(&AppDIContainer, &AppConfig)
}

func startRESTServer(appDIContainer *config.AppDIContainer, appConfig *config.AppConfig) {
	server := gin.Default()

	handlers.RegisterRoutes(server, &AppConfig, &AppDIContainer)

	var addr string = fmt.Sprintf(":%d", AppConfig.Server.Port)
	server.Run(addr)

}

func listenForShutDown() {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	AppDIContainer.ShuttingDown = true
	server_setup.ShutDownServer(&AppDIContainer, &AppConfig)
	fmt.Println("Shutdown complete.")

	os.Exit(0)
}
