package configUpdate

import (
	"context"
	"github.com/AlexandrLevkovets/opcua"
	"github.com/gin-gonic/gin"
	"sync"
	"web_publisher/internal/models"
	"web_publisher/internal/tarantool_db_client"
	"web_publisher/internal/tarantool_http_client"
)

type ConfigUpdaterV2 struct {
	sync.Mutex
	ConfigClient  map[*models.MachineConfig]*opcua.Client
	UpdateChannel chan struct{}
	CancelFunc    map[*models.MachineConfig]context.CancelFunc
	TarantoolClient
}

type TarantoolClient struct {
	TarantoolApi    tarantool_http_client.TarantoolHTTPClient
	TarantoolLeader tarantool_db_client.TarantoolDBClient
	TarantoolAny    tarantool_db_client.TarantoolDBClient
}

func (t *TarantoolClient) Configure(ctx context.Context) {
	t.TarantoolApi = tarantool_http_client.GetTarantoolHTTPClient("tarantool_api.json")(ctx)
	t.TarantoolAny = tarantool_db_client.GetTarantoolDBClientByKey("tarantool_conn_any.json")(ctx, false)
	t.TarantoolLeader = tarantool_db_client.GetTarantoolDBClientByKey("tarantool_conn_leader.json")(ctx, true)

}

func AddServerConfig(cfgUpdater ConfigUpdater) func(c *gin.Context) {
	return func(c *gin.Context) {
		// cfgToAdd models.ConfigSpace - body

	}
}

func UpdateServerConfig(cfgUpdater ConfigUpdater) func(c *gin.Context) {
	return func(c *gin.Context) {
		//	cfgToUpdate models.ConfigSpace - body
	}
}

func DeleteServerConfig(cfgUpdater ConfigUpdater) func(c *gin.Context) {
	return func(c *gin.Context) {
		// body - serverURL, machineName string
	}
}

func GetServerConfig(cfgUpdater ConfigUpdater) func(c *gin.Context) {
	return func(c *gin.Context) {
		//serverURL, machineName string - body
	}
}

func GetAllServerConfigs(c *gin.Context) {

}
