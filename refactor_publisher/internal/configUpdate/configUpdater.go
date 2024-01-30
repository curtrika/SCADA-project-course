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

// AddConfig добавляет новую конфигурацию.
func (cu *ConfigUpdater) UpdateConfig(newCfg *models.Config) {

	endpoint := newCfg.Endpoint
	if _, exists := cu.CurrentConfigs[endpoint]; !exists {
		logrus.Warnf("No config with such endpoint: %v", endpoint)
	}

	OPCClient := cu.OpcClients[endpoint]
	err := client.CloseClient(context.Background(), OPCClient)
	if err != nil {
		logrus.Warnf("can't close connection to OPC UA, err: %v", err)
	}

	// Знаю,что код ниже будет повторять AddConfig. Однако сделано так, чтобы
	// избежать гонки и конфликтов с мьютексом
	OPCClient, err = client.SetupOPCUAConnection(*newCfg)
	if err != nil {
		logrus.Warnf("can't setup connection to OPC UA, err: %v", err)
	}
	cu.Lock()
	cu.OpcClients[endpoint] = OPCClient
	cu.SubNodes[endpoint] = newCfg.NeedSubNodeDisplayName
	cu.CurrentConfigs[endpoint] = newCfg
	cu.ConfigUpdateCh <- struct{}{}
	cu.Unlock()
}

func (cu *ConfigUpdater) AddConfig(cfgToAdd *models.Config) {
	cu.Lock()
	defer cu.Unlock()

	endpoint := cfgToAdd.Endpoint
	OPCClient, err := client.SetupOPCUAConnection(*cfgToAdd)
	if err != nil {
		logrus.Warnf("can't setup connection to OPC UA, err: %v", err)
	}

	cu.OpcClients[endpoint] = OPCClient
	cu.SubNodes[endpoint] = cfgToAdd.NeedSubNodeDisplayName
	cu.CurrentConfigs[endpoint] = cfgToAdd
	cu.ConfigUpdateCh <- struct{}{}
}

func (cu *ConfigUpdater) DeleteConfig(endpoint string) {
	cu.Lock()
	defer cu.Unlock()

	delete(cu.CurrentConfigs, endpoint)
	if OPCClient, exists := cu.OpcClients[endpoint]; exists {
		err := client.CloseClient(context.Background(), OPCClient)
		if err != nil {
			logrus.Printf("Error closing client for host %s: %v", endpoint, err)
		}
		delete(cu.OpcClients, endpoint)
		delete(cu.SubNodes, endpoint)
	}
}

func (cu *ConfigUpdater) GetConfig(endpoint string) (*models.Config, error) {
	cu.Lock()
	defer cu.Unlock()
	if currCfg, exists := cu.CurrentConfigs[endpoint]; exists {
		return currCfg, nil
	}

	return nil, fmt.Errorf("no such config for this endpoint %s", endpoint)
}
