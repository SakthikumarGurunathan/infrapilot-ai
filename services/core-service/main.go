
package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)


type Server struct {

	ID string `json:"id"`
	Hostname string `json:"hostname"`
	IPAddress string `json:"ip_address"`
	Status string `json:"status"`
	Cpuusage float64 `json:"cpu_usage"`
	Memoryusage float64 `json:"memory_usage"`
	
}

var servers = []Server{
  {
    ID: "srv-001",
    Hostname: "production-server-01",
    IPAddress: "192.168.1.10",
    Status: "healthy",
    Cpuusage: 45,
    Memoryusage: 60,
  },
  {
    ID: "srv-002",
    Hostname: "production-server-02",
    IPAddress: "192.168.1.11",
    Status: "critical",
    Cpuusage: 96,
    Memoryusage: 85,
  },
 
}


func getServers(c *gin.Context){
	c.JSON(http.StatusOK, gin.H{
		"servers": servers,
		"total": len(servers),
	})
}

func main() {
	router := gin.Default()

	v1:= router.Group("/api/v1")
	{
		v1.GET("/servers", getServers)
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": "infrapilot-core",
		})
	})

	log.Println("InfraPilot Core Service starting on port 8080")

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
