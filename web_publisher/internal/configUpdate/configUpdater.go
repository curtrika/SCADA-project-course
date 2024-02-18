package configUpdate

import (
	"context"
	"fmt"
	"github.com/AlexandrLevkovets/opcua"
	"github.com/sirupsen/logrus"
	"sync"
	opc_client "web_publisher/internal/OPC"
	"web_publisher/internal/models"
)

type ConfigUpdater struct {
	sync.Mutex
	OpcClients     map[string]*opcua.Client
	CurrentConfigs map[string]*models.Config
	ConfigUpdateCh chan struct{}
	CancelFuncs    map[string]context.CancelFunc
}

func NewConfigUpdaterV2() *ConfigUpdater {
	return &ConfigUpdater{
		OpcClients:     make(map[string]*opcua.Client),
		CurrentConfigs: make(map[string]*models.Config),
		ConfigUpdateCh: make(chan struct{}, 1),
		CancelFuncs:    make(map[string]context.CancelFunc),
	}
}

func (cu *ConfigUpdater) UpdateConfig(newCfg *models.Config) error {
	fmt.Printf("GOT CONFIG: %v", newCfg)
	endpoint := newCfg.Endpoint
	fmt.Println(cu.CurrentConfigs[endpoint])
	if _, exists := cu.CurrentConfigs[endpoint]; !exists {
		logrus.Warnf("No config with such endpoint: %v", endpoint) // ?
		return fmt.Errorf("no config with such endpoint: %s", endpoint)
	}

	cu.cancelExistingGoroutine(endpoint)

	OPCClient := cu.OpcClients[endpoint]
	err := opc_client.CloseClient(context.Background(), OPCClient)
	if err != nil {
		logrus.Warnf("can't close connection to OPC UA, err: %v", err)
		return fmt.Errorf("can't close connection to OPC UA, err: %w", err)
	}

	// Знаю,что код ниже будет повторять AddConfig. Однако сделано так, чтобы
	// избежать гонки и конфликтов с мьютексом
	// TODO передать под AddOrUpdate по имени функции
	// TODO в связке с таранутлом скорее всего придется юзать один метод
	OPCClient, err = opc_client.SetupOPCUAConnection(*newCfg)
	if err != nil {
		logrus.Warnf("can't setup connection to OPC UA, err: %v", err)
		return fmt.Errorf("can't setup connection to OPC UA, err: %w", err)
	}

	// Создаем новый контекст и связываем его с каналом отмены
	_, cancel := context.WithCancel(context.Background())
	cu.addCancelFunc(endpoint, cancel)

	cu.Lock()
	cu.OpcClients[endpoint] = OPCClient
	cu.CurrentConfigs[endpoint] = newCfg
	cu.ConfigUpdateCh <- struct{}{}
	cu.Unlock()
	return nil
}

func (cu *ConfigUpdater) AddConfig(cfgToAdd *models.Config) {
	cu.Lock()
	defer cu.Unlock()

	endpoint := cfgToAdd.Endpoint
	OPCClient, err := opc_client.SetupOPCUAConnection(*cfgToAdd)
	if err != nil {
		logrus.Warnf("can't setup connection to OPC UA, err: %v", err)
	}

	cu.OpcClients[endpoint] = OPCClient
	cu.CurrentConfigs[endpoint] = cfgToAdd
	fmt.Println(cu.CurrentConfigs[endpoint])
	cu.ConfigUpdateCh <- struct{}{}
}

func (cu *ConfigUpdater) DeleteConfig(endpoint string) {
	cu.Lock()
	defer cu.Unlock()

	delete(cu.CurrentConfigs, endpoint)
	if OPCClient, exists := cu.OpcClients[endpoint]; exists {
		err := opc_client.CloseClient(context.Background(), OPCClient)
		if err != nil {
			logrus.Warnf("Error closing client for host %s: %v", endpoint, err)
		}
		delete(cu.OpcClients, endpoint)
	}
	cu.ConfigUpdateCh <- struct{}{}
}

func (cu *ConfigUpdater) GetConfig(endpoint string) (*models.Config, error) {
	cu.Lock()
	defer cu.Unlock()
	if currCfg, exists := cu.CurrentConfigs[endpoint]; exists {
		logrus.Warnf("can't find config for this ednpoint: %s", endpoint)
		return currCfg, nil
	}
	return nil, fmt.Errorf("no such config for this endpoint %s", endpoint)
}

func (cu *ConfigUpdater) GetAllConfigs() []*models.Config {
	var cfgTogive []*models.Config
	cu.Lock()
	defer cu.Unlock()
	for endpoint := range cu.CurrentConfigs {
		cfgTogive = append(cfgTogive, cu.CurrentConfigs[endpoint])
	}
	return cfgTogive
}

func (cu *ConfigUpdater) addCancelFunc(endpoint string, cancel context.CancelFunc) {
	cu.Lock()
	cu.CancelFuncs[endpoint] = cancel
	cu.Unlock()
}

func (cu *ConfigUpdater) cancelExistingGoroutine(endpoint string) {
	cu.Lock()
	defer cu.Unlock()
	if cancel, exists := cu.CancelFuncs[endpoint]; exists {
		// Отменяем выполнение существующей горутины
		cancel()
		// Удаляем отмененную функцию из карты
		delete(cu.CancelFuncs, endpoint)
	}
}
