package processManager

import (
	"context"
	"fmt"
	"github.com/AlexandrLevkovets/opcua"
	"github.com/AlexandrLevkovets/opcua/ua"
	"github.com/sirupsen/logrus"
	"log"
	"reflect"
	"sync"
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
	tarantoolAPi := tarantool_db_client.GetTarantoolDBClientByKey("tarantool_conn_leader.json")(ctx, true)
	return &ProcessManager{
		tarantoolLeader: tarantoolAPi,
		mu:              sync.Mutex{},
		CurrentConfigs:  make(map[string]*models.MachineConfig),
		processes:       make(map[string]*Process),
		cancelFunc:      make(map[string]context.CancelFunc),
		UpdChan:         make(chan models.MessageToCommunicate, 1),
	}
}

func (pm *ProcessManager) StartProcess(ctx context.Context, machineConfig *models.MachineConfig) {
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
		case message := <-pm.UpdChan:
			logrus.Infof("Got message %v", message)
			// Запускаем горутину для каждого endpoint
			for endpoint := range pm.CurrentConfigs {
				fmt.Println(pm.CurrentConfigs[endpoint])
				go pm.processData(ctx, endpoint, message.MapAny)
			}
		}
	}
}

func (pm *ProcessManager) processData(ctx context.Context, endpoint string, m map[string]reflect.Type) {
	// Создаем новый контекст и связываем его с каналом отмены
	ctx, cancel := context.WithCancel(ctx)

	// Сохраняем cancel функцию для возможности отмены выполнения горутины
	pm.mu.Lock()
	pm.cancelFunc[endpoint] = cancel
	currCfg, ok := pm.CurrentConfigs[endpoint]
	if !ok {
		logrus.Warnf("can't get data")
	}
	pm.mu.Unlock()
	for {
		// Проверяем ctx.Done() для возможности отмены выполнения
		select {
		case <-ctx.Done():
			return
		default:
			mainNodeID, err := opcClient.GetMainNodeID(pm.processes[endpoint].OPCClient, *currCfg)
			if err != nil {
				logrus.Warnf("can't get main node ID, err: %v", err)
				continue
			}
			// Получение всех внутренних нод по айдишнику главной
			nodes, err := opcClient.BrowseAllNodesFromHandler(pm.processes[endpoint].OPCClient, mainNodeID)
			if err != nil {
				// Обработка ошибки получения узлов
				logrus.Warnf("Error browsing nodes: %v", err)
				continue
			}
			// Подписка на изменения
			notifyCh, subList, subMap, err := opcClient.SubscribeToNodes(ctx, pm.processes[endpoint].OPCClient, m, nodes)
			if err != nil {
				// Обработка ошибки подписки на узлы
				logrus.Warnf("Error subscribing to nodes: %v", err)
				continue
			}
			// Мониторинг изменений
			pm.monitorChanges(endpoint, notifyCh, subMap, subList)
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

func (pm *ProcessManager) monitorChanges(endpoint string, notifyCh <-chan *opcua.PublishNotificationData, subMap map[uint32]string, subList []*opcua.Subscription) {
	//TODO get tarantool client to save data\
	//timeout := time.After(time.Second * 10)
	logrus.Info("Start monitoring")
	dataMap := make(map[string]interface{})
	for {
		select {
		//case <-timeout:
		//	log.Println("TImeout reached")
		//	opcClient.CloseSubscriptions(context.Background(), subList)
		case res := <-notifyCh:
			if res.Error != nil {
				log.Print(res.Error)
				continue
			}
			switch x := res.Value.(type) {
			case *ua.DataChangeNotification:
				for _, item := range x.MonitoredItems {
					data := item.Value.Value.Value()
					log.Printf("[%v]Got item to monitor with sub node name %v = %v", endpoint, subMap[res.SubscriptionID], data)
					dataMap[subMap[res.SubscriptionID]] = data
					currCfg := pm.CurrentConfigs[endpoint]
					functionName := "space_" + currCfg.ServerURL + "_" + currCfg.MachineName + "_" + currCfg.ProcessName
					var dataTar struct {
						Body string `msgpack:"body"`
					}
					fmt.Println(currCfg, functionName)
					err := pm.tarantoolLeader.CallWithOutput(functionName+"_import_data", []interface{}{}, []interface{}{&dataTar})
					if err != nil {
						logrus.Warnf("error with pavuk, err :%v", err)
					}
				}
			}
		}
	}
}
