package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/SakthikumarGurunathan/infrapilot-ai/services/core-service/internal/handler"
)

func SetupRouter(h *handler.ServerHandler) *gin.Engine {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": "infrapilot-core",
		})
	})

	v1 := r.Group("/api/v1")

	servers := v1.Group("/servers")
	{
		servers.POST("", h.CreateServer)
		servers.GET("", h.GetAllServers)
		servers.GET("/:id", h.GetServerByID)
		servers.PUT("/:id", h.UpdateServer)
		servers.DELETE("/:id", h.DeleteServer)
	}

	return r
}
