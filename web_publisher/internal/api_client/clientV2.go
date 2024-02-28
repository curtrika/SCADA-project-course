package api_client

import (
	"github.com/gin-gonic/gin"
	"web_publisher/internal/models"
)

func (s *APIService) StartAPIV2(ginCfg *models.GinConfig) {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()
	// server === config in tarantool
	serverGroup := router.Group("/config")
	serverGroup.POST("/new_config", s.AddServerConfig())
	serverGroup.POST("/change_config", boba)
	serverGroup.POST("/delete_config", boba)
	serverGroup.GET("/get_config", boba)
	processGroup := router.Group("/process")
	// Ручки на добавление нет, потому что конфиг процесса получаем при обогащении
	// Но хранить процессы необходимо, поскольку есть другие ручки и он нужен для горутин
	processGroup.POST("/change_process", boba)
	processGroup.POST("/delete_process", boba)
	processGroup.GET("get_process", boba)
	err := router.Run(ginCfg.Host + ":" + ginCfg.Port)
	if err != nil {
		return
	}
}

func boba(c *gin.Context) {
	c.String(200, "Hello world")
}
