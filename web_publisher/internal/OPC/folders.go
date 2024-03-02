package OPC

import (
	"context"
	"fmt"
	"github.com/AlexandrLevkovets/opcua"
	"github.com/AlexandrLevkovets/opcua/ua"
	"github.com/sirupsen/logrus"
)

func GetAllFoldersFromServer(client *opcua.Client, displayName string) (*ua.ExpandedNodeID, error) {
	// Создание запроса на чтение всех узлов
	ctx := context.Background()
	request := &ua.BrowseRequest{
		NodesToBrowse: []*ua.BrowseDescription{
			{
				NodeID:          ua.NewNumericNodeID(0, 85), // Используйте ObjectIdsObjectsFolder для обзора объектов
				BrowseDirection: ua.BrowseDirectionForward,
				ReferenceTypeID: ua.NewNumericNodeID(0, 35), // Используйте ReferenceIdsOrganizes для обзора организаций
				IncludeSubtypes: true,
				NodeClassMask:   uint32(ua.NodeClassAll),
				ResultMask:      uint32(ua.BrowseResultMaskAll),
			},
		},
	}

	// Выполнение запроса на чтение
	response, err := client.Browse(ctx, request)
	if err != nil {
		//log.Fatal("Ошибка при выполнении запроса на чтение узлов:", err)
		return nil, fmt.Errorf("error browsing requested node, err: %w", err)
	}

	// Поиск нужной папки
	for _, result := range response.Results {
		for _, reference := range result.References {
			if reference.DisplayName.Text == displayName {
				return reference.NodeID, nil
			}
		}
	}
	logrus.Warnf("can't find requests node")
	return nil, nil
}
