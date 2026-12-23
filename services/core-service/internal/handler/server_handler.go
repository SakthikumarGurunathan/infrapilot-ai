package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/SakthikumarGurunathan/infrapilot-ai/services/core-service/internal/model"
	"github.com/SakthikumarGurunathan/infrapilot-ai/services/core-service/internal/repository"
	"github.com/SakthikumarGurunathan/infrapilot-ai/services/core-service/internal/service"
)

type ServerHandler struct {
	service *service.ServerService
}

func NewServerHandler(
	service *service.ServerService,
) *ServerHandler {
	return &ServerHandler{service: service}
}

func (h *ServerHandler) CreateServer(c *gin.Context) {
	var req model.CreateServerRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
		})
		return
	}

	server, err := h.service.CreateServer(
		c.Request.Context(),
		req,
	)

	if errors.Is(err, repository.ErrDuplicate) {
		c.JSON(http.StatusConflict, gin.H{
			"error": "Hostname already exists",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create server",
		})
		return
	}

	c.JSON(http.StatusCreated, server)
}

func (h *ServerHandler) GetAllServers(c *gin.Context) {
	servers, err := h.service.GetAllServers(
		c.Request.Context(),
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve servers",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"servers": servers,
		"total":   len(servers),
	})
}

func (h *ServerHandler) GetServerByID(c *gin.Context) {
	id := c.Param("id")

	server, err := h.service.GetServerByID(
		c.Request.Context(),
		id,
	)

	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Server not found",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve server",
		})
		return
	}

	c.JSON(http.StatusOK, server)
}

func (h *ServerHandler) UpdateServer(c *gin.Context) {
	var req model.UpdateServerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	server, err := h.service.UpdateServer(c.Request.Context(), c.Param("id"), req)
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Server not found"})
		return
	}
	if errors.Is(err, repository.ErrDuplicate) {
		c.JSON(http.StatusConflict, gin.H{"error": "Hostname already exists"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update server"})
		return
	}

	c.JSON(http.StatusOK, server)
}

func (h *ServerHandler) DeleteServer(c *gin.Context) {
	err := h.service.DeleteServer(c.Request.Context(), c.Param("id"))
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Server not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete server"})
		return
	}

	c.Status(http.StatusNoContent)
}
