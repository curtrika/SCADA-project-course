package publisher

import (
	"context"
	"fmt"
	"github.com/sirupsen/logrus"
	"web_publisher/internal/configUpdate"
)

func ProcessData(ctx context.Context, configUpdater *configUpdate.ConfigUpdater) {
	for {
		select {
		case <-configUpdater.ConfigUpdateCh:
			// Обработка изменений конфигурации

			// Получение текущей конфигурации
			currentConfig := configUpdater.CurrentConfigs[endpoint]
			fmt.Printf("Current config: %+v\n", currentConfig)

			mainNodeID, err := service.GetMainNodeID(configUpdater.OpcClients[endpoint], *currentConfig)
			// Получение всех внутренних нод по айдишнику главной
			nodes, err := service.BrowseAllNodesFromHandler(configUpdater.OpcClients[endpoint], mainNodeID)
			if err != nil {
				// Обработка ошибки получения узлов
				logrus.Warnf("Error browsing nodes: %v", err)
				continue
			}

			// Подписка на изменения
			notifyCh, subscriptionArray, subMap, err := service.SubscribeToNodes(ctx, configUpdater.OpcClients[endpoint], *currentConfig, nodes)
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
