package api_client

import (
	"github.com/gin-gonic/gin"
	"web_publisher/internal/configUpdate"
)

func StartAPI(configUpdater *configUpdate.ConfigUpdater) {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	configGroup := router.Group("/config")
	configGroup.POST("/update", HandleUpdateConfig(configUpdater))
	configGroup.POST("/add", HandlerAddConfig(configUpdater))
	configGroup.POST("/delete", HandlerDeleteConfig(configUpdater))
	configGroup.GET("/get", HandlerGetConfig(configUpdater))
	configGroup.GET("/getAll", HandlerGetAllConfigs(configUpdater))
	err := router.Run("localhost:8080")
	if err != nil {
		return
	}
}
