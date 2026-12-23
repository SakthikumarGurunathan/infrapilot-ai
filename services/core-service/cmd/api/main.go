package main

import (
	"log"

	"github.com/SakthikumarGurunathan/infrapilot-ai/services/core-service/internal/handler"
	"github.com/SakthikumarGurunathan/infrapilot-ai/services/core-service/internal/repository"
	"github.com/SakthikumarGurunathan/infrapilot-ai/services/core-service/internal/router"
	"github.com/SakthikumarGurunathan/infrapilot-ai/services/core-service/internal/service"
)

func main() {
	repo := repository.NewMemoryServerRepository()

	serverService := service.NewServerService(repo)

	serverHandler := handler.NewServerHandler(serverService)

	r := router.SetupRouter(serverHandler)

	log.Println("InfraPilot Core Service starting on port 8080")

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
