package main

import (
	"context"
	"github.com/AlexandrLevkovets/opcua"
	"github.com/sirupsen/logrus"
	"log"
	"refactor_publisher/internal/client"
	"refactor_publisher/internal/models"
	"refactor_publisher/internal/service"
	"refactor_publisher/internal/utils"
)

func main() {
	ctx := context.Background()
	cfg, _ := utils.ParseConfig("config.json")
	logrus.Printf("Got host: %v", cfg.Endpoint)
	OPCClient, err := client.SetupOPCUAConnection(*cfg)
	if err != nil {
		//TODO handle
		logrus.Panicf("can't setup connection to OPC UA server: %v", err)
	}
	defer func(ctx context.Context, OPCClient *opcua.Client) {
		err := client.CloseClient(ctx, OPCClient)
		if err != nil {
			//TODO handle
			logrus.Panicf("error while closing connection, err: %v", err)
		}
	}(ctx, OPCClient)

	mainNodeID, err := service.GetMainNodeID(OPCClient, *cfg)
	if err != nil {
		//TODO handle
		log.Panic(err)
	}

	var nodes []models.NodeDef
	// Получение всех внутренних нод по айдишнику главной
	nodes, err = service.BrowseAllNodesFromHandler(OPCClient, mainNodeID)
	if err != nil {
		//TODO handle
		log.Panic(err)
	}

	// Подписочки)))
	//var subscriptionArray []*opcua.Subscription
	//var subMap = make(map[uint32]*ua.NodeID)
	notifyCh, subscriptionArray, subMap, err := service.SubscribeToNodes(ctx, OPCClient, *cfg, nodes)
	defer service.CloseSubscriptions(ctx, subscriptionArray)
	service.MonitorChanges(notifyCh, subMap)
}

//1. мейн разделить на две функции
// Первая возращает смерженный канал
// Вторая занимается чтением изменений в канале
//2. Сделать маппинг хост - канал чтобы выполнять запросы на удаление ненужного станка
//3. Реализовать тарантул коннекшен и отправку данных в него
//4. Посмотреть в сторону записи в ноду значений для управления
