package api

import (
	"github.com/gin-gonic/gin"
	"web_publisher/internal/configUpdate"
)

func StartAPI(configUpdater *configUpdate.ConfigUpdater) {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	configGroup := router.Group("/config")
	configGroup.POST("/update", HandleUpdateConfig(configUpdater))
	err := router.Run("localhost:8080")
	if err != nil {
		return
	}
}
