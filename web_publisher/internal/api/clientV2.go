package api

import (
	"github.com/gin-gonic/gin"
)

func StartAPIV2() {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	ServerGroup := router.Group("/server")
	ServerGroup.POST("/update", HandleUpdateConfigV2(nil))
	ServerGroup.POST("/add", HandlerAddConfigV2(nil))
	ServerGroup.POST("/delete", HandlerDeleteConfigV2(nil))
	ServerGroup.GET("/get", HandlerGetConfigV2(nil))
	//ServerGroup.GET("/getAll", HandlerGetAllConfigs(configUpdater))
	err := router.Run("localhost:8080")
	if err != nil {
		return
	}
}
