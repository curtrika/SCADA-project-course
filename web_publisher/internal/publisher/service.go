package publisher

import (
	"context"
	"fmt"
	"github.com/AlexandrLevkovets/opcua"
	"github.com/AlexandrLevkovets/opcua/ua"
	"github.com/sirupsen/logrus"
	"log"
	"time"
	"web_publisher/internal/OPC"
	"web_publisher/internal/configUpdate"
)

func ProcessConfiguration(ctx context.Context, configUpdater *configUpdate.ConfigUpdater) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-configUpdater.ConfigUpdateCh:

			// Запускаем горутину для каждого endpoint
			for endpoint := range configUpdater.CurrentConfigs {
				go processData(ctx, configUpdater, endpoint)
			}

			// Проверяем, если какая-то горутина работает, но не упоминается в конфиге, то завершаем её
			configUpdater.Lock()
			for runningEndpoint, cancelFunc := range configUpdater.CancelFuncs {
				if _, exists := configUpdater.CurrentConfigs[runningEndpoint]; !exists {
					fmt.Println("deleting")
					// В configUpdater удален endpoint, отменяем выполнение горутины
					cancelFunc()
					delete(configUpdater.CancelFuncs, runningEndpoint)
				}
			}
			configUpdater.Unlock()
		}
	}
}

func processData(ctx context.Context, cfgUpdater *configUpdate.ConfigUpdater, endpoint string) {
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
			notifyCh, _, subMap, err := OPC.SubscribeToNodes(ctx, cfgUpdater.OpcClients[endpoint], *currCfg, nodes)
			if err != nil {
				// Обработка ошибки подписки на узлы
				logrus.Warnf("Error subscribing to nodes: %v", err)
				continue
			}
			// Мониторинг изменений
			MonitorChanges(notifyCh, subMap, endpoint, cfgUpdater)
		}
	}
}

/*
	ЧТО НЕОБХОДИМО СДЕЛАТЬ

		После истечения 10 секунд того как в канал перестали поступать даннные (сервер упал/тачка офф),
			то необходимо удалить старый коннект к серверу и попытаться подключиться снова с конфигурацией, которая была
			ВАЖНО: существует метод updateConfig в api, который удаляет старый коннект и создает новый
					может быть стоит использовать его
			НО: при использовании метода updateConfig, MonitorChanges считает, что даные перестали поступать и
				спустя 10 секунд заходить в case <-time.After(timeout).
				ТАКОГО БЫТЬ НЕ ДОЛЖНО

*/

func MonitorChanges(notifyCh <-chan *opcua.PublishNotificationData, subMap map[uint32]*ua.NodeID, endpoint string, cfgUpd *configUpdate.ConfigUpdater) {
	//TODO get tarantool client to save data\
	timeout := 10 * time.Second
	lastEventTime := time.Now()
	SubMap := subMap
	NotifyCh := notifyCh

	for {
		select {
		case res := <-NotifyCh:
			if res.Error != nil {
				log.Print(res.Error)
				continue
			}
			lastEventTime = time.Now()
			switch x := res.Value.(type) {
			case *ua.DataChangeNotification:
				for _, item := range x.MonitoredItems {
					data := item.Value.Value.Value()
					log.Printf("MonitoredItem with client handle,  %v = %v, %v", SubMap[res.SubscriptionID], data, x.DiagnosticInfos)
				}
			}
		case <-time.After(timeout):
			elapsed := time.Since(lastEventTime)
			if elapsed >= timeout {
				log.Printf("No data received for %v. Reconnecting...", elapsed)
				OPCClient, err := OPC.SetupOPCUAConnection(*cfgUpd.CurrentConfigs[endpoint])
				if err != nil {
					log.Printf("got err %v", err)
					continue
				}
				log.Println("connect est")
				mainNodeID, err := OPC.GetMainNodeID(OPCClient, *cfgUpd.CurrentConfigs[endpoint])
				if err != nil {
					log.Printf("Error getting main node ID: %v", err)
					continue
				}
				nodes, err := OPC.BrowseAllNodesFromHandler(OPCClient, mainNodeID)
				if err != nil {
					log.Printf("Error browsing nodes: %v", err)
					continue
				}
				NotifyCh, _, SubMap, err = OPC.SubscribeToNodes(context.Background(), OPCClient, *cfgUpd.CurrentConfigs[endpoint], nodes)
				if err != nil {
					log.Printf("Error subscribing to nodes: %v", err)
					continue
				}
			}
		}
	}
}
