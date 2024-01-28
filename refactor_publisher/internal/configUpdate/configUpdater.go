package configUpdate

import (
	"context"
	"fmt"
	"github.com/AlexandrLevkovets/opcua"
	"github.com/sirupsen/logrus"
	"refactor_publisher/internal/client"
	"refactor_publisher/internal/models"
	"sync"
)

type ConfigUpdater struct {
	sync.Mutex
	OpcClients     map[string]*opcua.Client
	CurrentConfigs map[string]*models.Config
	SubNodes       map[string][]string
	DoneCh         chan struct{}
	ConfigUpdateCh chan struct{}
}

// NewConfigUpdaterV2 создает новый экземпляр ConfigUpdaterV2.
func NewConfigUpdaterV2() *ConfigUpdater {
	return &ConfigUpdater{
		OpcClients:     make(map[string]*opcua.Client),
		CurrentConfigs: make(map[string]*models.Config),
		SubNodes:       make(map[string][]string),
		DoneCh:         make(chan struct{}),
		ConfigUpdateCh: make(chan struct{}, 1),
	}
}

// AddConfigV2 добавляет новую конфигурацию.
func (cu *ConfigUpdater) AddConfig(newConfig *models.Config) {
	OPCClient, err := client.SetupOPCUAConnection(*newConfig)
	fmt.Println("Created new OPC client")
	if err != nil {
		logrus.Panicf("can't setup conn to OPCUA, err:%v", err)
	}
	cu.Lock()
	cu.CurrentConfigs[newConfig.Endpoint] = newConfig
	cu.OpcClients[newConfig.Endpoint] = OPCClient
	cu.SubNodes[newConfig.Endpoint] = newConfig.NeedSubNodeDisplayName
	cu.updateHostsMap()
	cu.Unlock()
}

// UpdateConfigV2 обновляет конфигурацию.
func (cu *ConfigUpdater) UpdateConfig(oldConfig, newConfig *models.Config) {
	endPoint := oldConfig.Endpoint
	fmt.Printf("Old config V2: %+v\n\nNew config V2:%+v\n\n", oldConfig, newConfig)

	cu.Lock()
	currCfg, exists := cu.CurrentConfigs[endPoint]
	if !exists {
		logrus.Panicf("no such config for this endpoint: %v", endPoint)
		cu.Unlock()
		return
	}

	if currCfg.Endpoint != newConfig.Endpoint {
		cu.Unlock()
		cu.UpdateHost(oldConfig, newConfig)
		return
	}

	cu.UpdateNodes(oldConfig, newConfig)
	cu.CurrentConfigs[oldConfig.Endpoint] = newConfig
	cu.Unlock()

	// Отправляем уведомление в канал о изменении конфигурации
	cu.ConfigUpdateCh <- struct{}{}
}

func (cu *ConfigUpdater) UpdateHost(oldConfig, newConfig *models.Config) {
	fmt.Printf("got hosts to update V2: %v, %v\n", oldConfig.Endpoint, newConfig.Endpoint)
	fmt.Printf("client to close conn V2: %v\n", cu.OpcClients[oldConfig.Endpoint])
	err := client.CloseClient(context.Background(), cu.OpcClients[oldConfig.Endpoint])
	if err != nil {
		logrus.Panicf("can't close client connection, err: %v", err)
	}

	cu.AddConfig(newConfig)
}

func (cu *ConfigUpdater) UpdateNodes(oldConfig, newConfig *models.Config) {
	newNodes := newConfig.NeedSubNodeDisplayName
	cu.SubNodes[oldConfig.Endpoint] = newNodes
}

func (cu *ConfigUpdater) updateHostsMap() {
	cu.SubNodes = make(map[string][]string)
	for _, config := range cu.CurrentConfigs {
		cu.SubNodes[config.Endpoint] = config.NeedSubNodeDisplayName
	}
}
