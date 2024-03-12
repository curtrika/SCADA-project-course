package internal

import (
	"context"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"scada_tarantool_api/internal/models"
	"scada_tarantool_api/internal/tarantool_http_client"
)

type TarantoolProxy struct {
	tarantoolAPI tarantool_http_client.TarantoolHTTPClient
}

func NewTarantoolProxy(ctx context.Context) *TarantoolProxy {
	tarantoolAPI := tarantool_http_client.GetTarantoolHTTPClient("tarantool_api.json")(ctx)
	return &TarantoolProxy{
		tarantoolAPI: tarantoolAPI,
	}
}

func (p *TarantoolProxy) Run(ginCfg *models.GinConfig) {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()
	// TESTED
	configGroup := router.Group("/config")
	configGroup.POST("/new_config", p.NewConfig)
	configGroup.POST("/change_config", p.ChangeConfig)
	configGroup.POST("/delete_config", p.DeleteConfig)
	// TESTED
	processGroup := router.Group("/process")
	processGroup.POST("/new_process", p.NewProcess)
	processGroup.POST("/change_process", p.ChangeProcess)
	processGroup.POST("/delete_process", p.DeleteProcess)
	// TO TEST
	rolesGroup := router.Group("/roles")
	rolesGroup.POST("/new_role", p.NewRole)
	rolesGroup.POST("/change_role", p.ChangeRole)
	rolesGroup.POST("/delete_role", p.DeleteRole)
	// TO TEST
	userGroup := router.Group("/users")
	userGroup.POST("/new_user", p.NewUser)
	userGroup.POST("/change_user", p.ChangeUser)
	userGroup.POST("/delete_user", p.DeleteUser)
	// TO TEST
	docsGroup := router.Group("/docs")
	docsGroup.POST("/new_doc", p.NewDoc)
	docsGroup.POST("/change_doc", p.ChangeDoc)
	docsGroup.POST("/delete_doc", p.DeleteDoc)

	logrus.Infof("Starting proxy on host: %v, port: %v", ginCfg.Host, ginCfg.Port)
	err := router.Run(ginCfg.Host + ":" + ginCfg.Port)
	if err != nil {
		logrus.Panicf("Can't setup gin server. Host: %v Port: %v, err: %v", ginCfg.Host, ginCfg.Port, err)
	}

}
