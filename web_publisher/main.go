package main

import (
	"context"
	"fmt"
	"github.com/sirupsen/logrus"
	"log"
	"web_publisher/internal/OPC"
	"web_publisher/internal/api"
	"web_publisher/internal/configUpdate"
	"web_publisher/internal/utils"
)

func processConfiguration(ctx context.Context, configUpdater *configUpdate.ConfigUpdater) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-configUpdater.ConfigUpdateCh:
			// Создаем карту для отслеживания того, какие горутины уже запущены
			runningGoroutines := make(map[string]struct{})

			// Запускаем горутину для каждого endpoint
			for endpoint := range configUpdater.CurrentConfigs {
				runningGoroutines[endpoint] = struct{}{}
				go processData(ctx, configUpdater, endpoint)
			}

			// Проверяем, если какая-то горутина работает, но не упоминается в конфиге, то завершаем её
			configUpdater.Lock()
			for runningEndpoint, cancelFunc := range configUpdater.CancelFuncs {
				if _, exists := configUpdater.CurrentConfigs[runningEndpoint]; !exists {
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

	// Основная логика обработки данных
	for {
		// Проверяем ctx.Done() для возможности отмены выполнения
		select {
		case <-ctx.Done():
			// Выходим из цикла, если горутина отменена
			return
		default:
			fmt.Printf("Current config: %+v\n", currCfg)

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
			OPC.MonitorChanges(notifyCh, subMap)
		}
	}
}

func main() {
	cfgUpdater := configUpdate.NewConfigUpdaterV2()
	cfg, err := utils.ParseConfig("config.json")
	if err != nil {
		log.Fatalf("Error parsing initial configuration: %v", err)
	}
	// Установка начальной конфигурации
	cfgUpdater.AddConfig(cfg)
	go api.StartAPI(cfgUpdater)
	fmt.Println("Api started")
	ctx, cancel := context.WithCancel(context.Background())
	go processConfiguration(ctx, cfgUpdater)

	//for endpoint := range cfgUpdater.CurrentConfigs {
	//	go processData(ctx, cfgUpdater, endpoint)
	//}
	//processData(ctx, cfgUpdater, )
	fmt.Println("waiting for shutdown")
	utils.WaitForShutdown(cancel)
	//ctx, cancel := context.WithCancel(context.Background())
	//go publisher_service.ProcessData(ctx, cfgUpdater)
	//utils.WaitForShutdown(cancel)
}

/*
main
	инициализация конфига
	запуск API
		Update Config
			lock
			изменение структуры конфига по тому же эндпоинту
			unlock
			сообщение в канал о том, что поменялся конфиг для паблишера
		Add config
			lock
			Добавление новой конфигурации
			Создание функции cancel для этой горутины
			unlock
			сообщение в канал о том, что поменялся конфиг для паблишера
		Delete config
			lock
			Удаление конфигурации
			Вызов функции cancel для завершения работы горутины
*/
