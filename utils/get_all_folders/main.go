package get_all_folders

import (
	"context"
	"log"

	"github.com/gopcua/opcua"
	"github.com/gopcua/opcua/ua"
)

func GetAllFoldersFromServer(client *opcua.Client, displayName string) (*ua.ExpandedNodeID, ua.NodeClass, string, error) {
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
		log.Fatal("Ошибка при выполнении запроса на чтение узлов:", err)
		return nil, 0, "", err
	}

	// Вывод результатов
	for _, result := range response.Results {
		for _, reference := range result.References {
			if reference.DisplayName.Text == displayName {
				return reference.NodeID, reference.NodeClass, reference.DisplayName.Text, nil
			}
		}
	}

	return nil, 0, "", nil
}
