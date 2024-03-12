package api_client

import (
	"context"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"web_publisher/internal/models"
)

func (s *APIService) StartAPIV2(ctx context.Context, ginCfg *models.GinConfig) {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()
	serverGroup := router.Group("/config")
	serverGroup.POST("/new_config", s.AddServerConfig(ctx))
	serverGroup.POST("/delete_config", s.DeleteServerConfig(ctx))
	err := router.Run(ginCfg.Host + ":" + ginCfg.Port)
	if err != nil {
		logrus.Warnf("error running gin server, host: %v, port: %v", ginCfg.Host, ginCfg.Port)
		return
	}
}
