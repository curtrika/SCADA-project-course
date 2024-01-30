package api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"web_publisher/internal/configUpdate"
	"web_publisher/internal/models"
)

func HandleUpdateConfig(cfgUpdater *configUpdate.ConfigUpdater) func(c *gin.Context) {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Content-Type", "application/json")

		var NewConfig models.Config

		if err := c.ShouldBindJSON(&NewConfig); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		fmt.Println(NewConfig)
		cfgUpdater.UpdateConfig(&NewConfig)
		c.JSON(http.StatusOK, gin.H{"message": "Config updated successfully"})
	}
}

func HandlerAddConfig(cfgUpdater *configUpdate.ConfigUpdater) func(c *gin.Context) {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Content-Type", "application/json")

		var configToAdd models.Config

		if err := c.ShouldBindJSON(&configToAdd); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		fmt.Println(configToAdd)
		cfgUpdater.AddConfig(&configToAdd)
		c.JSON(http.StatusOK, gin.H{"message": "Config updated successfully"})
	}
}

func HandlerDeleteConfig(cfgUpdater *configUpdate.ConfigUpdater) func(c *gin.Context) {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Content-Type", "application/json")

		var data struct {
			Endpoint string `json:"Endpoint"`
		}
		if err := c.ShouldBindJSON(&data); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		fmt.Println(data.Endpoint)
		cfgUpdater.DeleteConfig(data.Endpoint)
		c.JSON(http.StatusOK, gin.H{"message": "Config deleted successfully"})
	}
}
