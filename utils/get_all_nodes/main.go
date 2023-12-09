package main

import (
	"context"
	"flag"
	"log"

	"github.com/gopcua/opcua"
	"github.com/gopcua/opcua/ua"
)

func main() {
	// Создание клиента OPC UA
	endpoint := flag.String("endpoint", "opc.tcp://localhost:49875", "OPC UA Endpoint URL")
	ctx := context.Background()
	c, err := opcua.NewClient(*endpoint)
	if err != nil {
		log.Fatal(err)
	}
	if err := c.Connect(ctx); err != nil {
		log.Fatal(err)
	}
	defer func(c *opcua.Client, ctx context.Context) {
		err := c.Close(ctx)
		if err != nil {

		}
	}(c, ctx)

	// Создание запроса на чтение всех узлов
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
	response, err := c.Browse(context.Background(), request)
	if err != nil {
		log.Fatal("Ошибка при выполнении запроса на чтение узлов:", err)
	}

	// Вывод результатов
	for _, result := range response.Results {
		for _, reference := range result.References {
			log.Printf("Узел ID: %v, Тип: %v, Имя: %v", reference.NodeID, reference.NodeClass, reference.DisplayName)
		}
	}
}
