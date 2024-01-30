package client

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"refactor_publisher/internal/configUpdate"
	"refactor_publisher/internal/models"
)

func HandleUpdateConfig(cfgUpdater *configUpdate.ConfigUpdater) func(c *gin.Context) {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Content-Type", "application/json")

		var updateRequest struct {
			NewConfig models.Config `json:"newConfig"`
		}

		if err := c.BindJSON(&updateRequest); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		cfgUpdater.UpdateConfig(&updateRequest.NewConfig)
		c.JSON(http.StatusOK, gin.H{"message": "Config updated successfully"})
	}
}
