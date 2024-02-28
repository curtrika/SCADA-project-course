package processManager

import (
	"context"
	"fmt"
	"github.com/AlexandrLevkovets/opcua"
	"github.com/sirupsen/logrus"
	"log"
	"sync"
	"time"
	opcClient "web_publisher/internal/OPC"
	"web_publisher/internal/models"
	"web_publisher/internal/tarantool_db_client"
)

type ProcessManager struct {
	tarantoolLeader tarantool_db_client.TarantoolDBClient
	mu              sync.Mutex
	CurrentConfigs  map[string]*models.MachineConfig
	processes       map[string]*Process
	cancelFunc      map[string]context.CancelFunc
	UpdChan         chan models.MessageToCommunicate
}

type Process struct {
	OPCClient  *opcua.Client
	ctx        context.Context
	cancelFunc context.CancelFunc
}

func NewProcessManager(ctx context.Context) *ProcessManager {
	tarantoolAPi := tarantool_db_client.GetTarantoolDBClientByKey("tarantool_api.json")(ctx, true)
	return &ProcessManager{
		tarantoolLeader: tarantoolAPi,
		mu:              sync.Mutex{},
		CurrentConfigs:  make(map[string]*models.MachineConfig),
		processes:       make(map[string]*Process),
		cancelFunc:      make(map[string]context.CancelFunc),
	}
}

func (pm *ProcessManager) StartProcess(ctx context.Context, machineConfig *models.MachineConfig, reflectMap map[string]any) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	endpoint := machineConfig.ServerURL
	mapEndpoint := machineConfig.ServerURL + machineConfig.MachineName
	machineCfg := machineConfig
	ctx, cancel := context.WithCancel(ctx)
	OPCClient, err := opcClient.SetupOPCUAConnection(endpoint)
	if err != nil {
		logrus.Warnf("can't setup connection to OPC UA, err: %v", err)
	}
	process := &Process{
		OPCClient:  OPCClient,
		cancelFunc: cancel,
	}
	pm.processes[mapEndpoint] = process
	pm.CurrentConfigs[mapEndpoint] = machineCfg

}

func (pm *ProcessManager) ProcessConfiguration(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-pm.UpdChan:

			// Запускаем горутину для каждого endpoint
			for endpoint := range pm.CurrentConfigs {
				go pm.processData(ctx, endpoint)
			}
		}
	}
}

func (pm *ProcessManager) processData(ctx context.Context, endpoint string) {
	// Создаем новый контекст и связываем его с каналом отмены
	ctx, cancel := context.WithCancel(ctx)

	// Сохраняем cancel функцию для возможности отмены выполнения горутины
	cfgUpdater.Lock()
	cfgUpdater.CancelFuncs[endpoint] = cancel
	currCfg := cfgUpdater.CurrentConfigs[endpoint]
	cfgUpdater.Unlock()

	for {
		// Проверяем ctx.Done() для возможности отмены выполнения
		select {
		case <-ctx.Done():
			return
		default:
			mainNodeID, err := OPC.GetMainNodeID(cfgUpdater.OpcClients[endpoint], *currCfg)
			// Получение всех внутренних нод по айдишнику главной
			nodes, err := OPC.BrowseAllNodesFromHandler(cfgUpdater.OpcClients[endpoint], mainNodeID)
			if err != nil {
				// Обработка ошибки получения узлов
				logrus.Warnf("Error browsing nodes: %v", err)
				continue
			}
			// Подписка на изменения
			notifyCh, subList, subMap, err := OPC.SubscribeToNodes(ctx, cfgUpdater.OpcClients[endpoint], *currCfg, nodes)
			if err != nil {
				// Обработка ошибки подписки на узлы
				logrus.Warnf("Error subscribing to nodes: %v", err)
				continue
			}
			fmt.Println(subList)
			// Мониторинг изменений
			OPC.CloseSubscriptions(ctx, subList)
			fmt.Println("Called close subs")
			MonitorChanges(notifyCh, subMap, subList)
		}
	}
}

/*
	ЧТО НЕОБХОДИМО СДЕЛАТЬ

		После истечения 10 секунд того как в канал перестали поступать даннные (сервер упал/тачка офф),
			то необходимо удалить старый коннект к серверу и попытаться подключиться снова с конфигурацией, которая была
			ВАЖНО: существует метод updateConfig в api_client, который удаляет старый коннект и создает новый
					может быть стоит использовать его
			НО: при использовании метода updateConfig, MonitorChanges считает, что даные перестали поступать и
				спустя 10 секунд заходить в case <-time.After(timeout).
				ТАКОГО БЫТЬ НЕ ДОЛЖНО

*/

func (pm *ProcessManager) monitorChanges(notifyCh <-chan *opcua.PublishNotificationData, subMap map[uint32]*ua.NodeID, subList []*opcua.Subscription) {
	//TODO get tarantool client to save data\
	timeout := time.After(time.Second * 10)
	for {
		select {
		case <-timeout:
			log.Println("TImeout reached")
			OPC.CloseSubscriptions(context.Background(), subList)
		case res := <-notifyCh:
			if res.Error != nil {
				log.Print(res.Error)
				continue
			}
			switch x := res.Value.(type) {
			case *ua.DataChangeNotification:
				for _, item := range x.MonitoredItems {
					data := item.Value.Value.Value()
					log.Printf("MonitoredItem with client handle,  %v = %v, %v", subMap[res.SubscriptionID], data, x.DiagnosticInfos)
				}
			}
		}
	}
}
