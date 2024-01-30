package service

import (
	"github.com/gin-gonic/gin"
	api_client "web_publisher/internal/api/client"
	"web_publisher/internal/configUpdate"
)

func startAPI(configUpdater *configUpdate.ConfigUpdater) {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	configGroup := router.Group("/config")
	configGroup.POST("/update", api_client.HandleUpdateConfig(configUpdater))
	err := router.Run("locahost:8080")
	if err != nil {
		return
	}
}
