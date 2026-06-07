package api

import (
	"encoding/json"
	"github.com/gin-gonic/gin"
	"go-gin/internal/service"
	"io"
	"net/http"
)

type MQApi struct {
	service.MQService
}

func NewMQApi() *MQApi {
	return &MQApi{}
}

type PublishRequest struct {
	Message string `json:"message"`
}

func (m *MQApi) Publish(c *gin.Context) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	req := &PublishRequest{}
	err = json.Unmarshal(body, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if ok := m.PublishMsg(req.Message); ok {
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
		return
	}

	c.JSON(http.StatusInternalServerError, gin.H{"message": "error"})
}
