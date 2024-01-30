package main

import (
	"context"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"log"
	api_client "refactor_publisher/internal/api/client"
	"refactor_publisher/internal/configUpdate"
	"refactor_publisher/internal/models"
	"refactor_publisher/internal/service"
	"refactor_publisher/internal/utils"
	"sync"
	"time"
)

func processData(ctx context.Context, cfgUpdater *configUpdate.ConfigUpdater, endpoint string, configReady *sync.Cond) {
	for {
		select {
		case <-cfgUpdater.ConfigUpdateCh:
			// Обработка изменений конфигурации

			cfgUpdater.Lock()
			// Получение текущей конфигурации
			currentConfig := cfgUpdater.CurrentConfigs[endpoint]
			cfgUpdater.Unlock()

			fmt.Printf("Current config: %+v\n", currentConfig)

			mainNodeID, err := service.GetMainNodeID(cfgUpdater.OpcClients[endpoint], *currentConfig)
			// Получение всех внутренних нод по айдишнику главной
			nodes, err := service.BrowseAllNodesFromHandler(cfgUpdater.OpcClients[endpoint], mainNodeID)
			if err != nil {
				// Обработка ошибки получения узлов
				logrus.Warnf("Error browsing nodes: %v", err)
				continue
			}

			// Подписка на изменения
			notifyCh, _, subMap, err := service.SubscribeToNodes(ctx, cfgUpdater.OpcClients[endpoint], *currentConfig, nodes)
			if err != nil {
				// Обработка ошибки подписки на узлы
				logrus.Warnf("Error subscribing to nodes: %v", err)
				continue
			}

			// Мониторинг изменений
			service.MonitorChanges(notifyCh, subMap)

			// Ожидание следующего уведомления или изменения конфигурации
		case <-ctx.Done():
			// Завершение работы при отмене контекста
			return
		}
	}
}

func startPublisher(cfgUpdater *configUpdate.ConfigUpdater) {

}

func startAPI(configUpdater *configUpdate.ConfigUpdater) {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	configGroup := router.Group("/config")
	configGroup.POST("/update", api_client.HandleUpdateConfig(configUpdater))
	err := router.Run("locahost:8080")
	if err != nil {
		return
	}
}

func main() {
	ctx := context.Background()
	configUpdater := configUpdate.NewConfigUpdaterV2()
	cfg, err := utils.ParseConfig("config.json")
	if err != nil {
		log.Fatalf("Error parsing initial configuration: %v", err)
	}
	// Установка начальной конфигурации
	configUpdater.AddConfig(cfg)

	// Мьютекс и условная переменная для синхронизации запуска горутин
	var mu sync.Mutex
	configReady := sync.NewCond(&mu)

	// Запуск горутины для мониторинга изменений
	for endpoint := range configUpdater.CurrentConfigs {
		go processData(ctx, configUpdater, endpoint, configReady)
	}
	// Ожидание завершения чтения начальной конфигурации
	configReady.Broadcast()

	// Запуск горутины для асинхронного обновления конфигов
	go func() {
		time.Sleep(5 * time.Second)

		// Пример изменения конфига (может быть получен из веб-интерфейса или другого источника)
		// Получение нового конфига из тарантула
		newConfig := &models.Config{
			Endpoint:               "localhost:49875",
			Policy:                 "None",
			Mode:                   "None",
			CertFile:               "",
			KeyFile:                "",
			NeedNodeDisplayName:    "Для симуляции",
			NeedSubNodeDisplayName: []string{"vrLevelA"},
		}

		// Уведомление ConfigUpdater о изменении конфига
		cfgCopy := *cfg
		configUpdater.UpdateConfig(&cfgCopy, newConfig)
	}()

	// Ожидание завершения работы
	select {}
}
