package utils

import (
	"context"
	"github.com/AlexandrLevkovets/opcua"
	"github.com/AlexandrLevkovets/opcua/ua"
	"github.com/sirupsen/logrus"
	"refactor_publisher/internal/client"
	"refactor_publisher/internal/models"
)

type ConfigUpdater struct {
	OPCClient *opcua.Client
	Nodes     []models.NodeDef
	NodeMap   map[*ua.NodeID]models.NodeDef
	// Другие поля, если необходимо
}

func (u *ConfigUpdater) NotifyConfigUpdate(cfg *models.Config) {
	// Создание мапы для быстрого поиска узлов по их именам
	oldNodeMap := make(map[string]*ua.NodeID)
	for _, node := range u.Nodes {
		oldNodeMap[node.BrowseName] = node.NodeID
	}

	// Обновление конфигурации OPC UA клиента
	newOPCClient, err := client.SetupOPCUAConnection(*cfg)
	if err != nil {
		logrus.Printf("Failed to update OPC UA client configuration: %v", err)
		return
	}

	// Закрытие старого клиента
	err = client.CloseClient(context.Background(), u.OPCClient)
	if err != nil {
		logrus.Printf("Error while closing the old OPC UA client: %v", err)
	}

	// Замена старого клиента на новый
	u.OPCClient = newOPCClient

	// Поиск узлов, которые нужно удалить
	var nodesToRemove []*ua.NodeID
	for name, oldNodeID := range oldNodeMap {
		found := false
		for _, newNode := range cfg.NeedSubNodeDisplayName {
			if name == newNode {
				found = true
				break
			}
		}
		if !found {
			nodesToRemove = append(nodesToRemove, oldNodeID)
		}
	}

	// Удаление узлов
	u.removeNodes(nodesToRemove)
}

func (u *ConfigUpdater) removeNodes(nodesToRemove []*ua.NodeID) {
	// Логика удаления узлов из мониторинга
	// ...

	// Удаление узлов из карты узлов
	for _, nodeID := range nodesToRemove {
		delete(u.NodeMap, nodeID)
	}

	// Дополнительные действия при удалении узлов
	// ...
}
