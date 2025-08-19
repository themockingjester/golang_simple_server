package server_setup

import (
	config "golang_ss/configs"
	"log"
)

func ShutDownServer(appDIContainer *config.AppDIContainer, appConfig *config.AppConfig) (bool, error) {

	// Server shutdown related tasks
	log.Println("Would run cleanup tasks...")
	appConfig.WaitGroup.Wait()
	return true, nil
}
