package main

import (
	"context"
	"github.com/AlexandrLevkovets/opcua"
	"github.com/AlexandrLevkovets/opcua/ua"
	"github.com/sirupsen/logrus"
	"log"
	"publisher_to_tarantool/models"
	"publisher_to_tarantool/utils"
	"time"
)

func setupOPCUAConnection(cfg models.Config) (*opcua.Client, error) {
	opcUaConfiguration := models.OpcUaClientFullConfig{
		Endpoint: cfg.Endpoint,
		Policy:   cfg.Policy,
		Mode:     cfg.Mode,
		CertFile: cfg.CertFile,
		KeyFile:  cfg.KeyFile,
	}
	client, err := utils.GetClient(opcUaConfiguration)
	if err != nil {
		return nil, err
	}

	return client, nil
}

func getMainNodeID(client *opcua.Client, cfg models.Config) (*ua.NodeID, error) {
	nodeID, err := utils.GetAllFoldersFromServer(client, cfg.NeedNodeDisplayName)
	if err != nil {
		return nil, err
	}
	return nodeID.NodeID, nil
}

func subscribeToNodes(ctx context.Context, client *opcua.Client, cfg models.Config, nodes []models.NodeDef) (<-chan *opcua.PublishNotificationData, []*opcua.Subscription, map[uint32]*ua.NodeID, error) {
	var notifyChArray []<-chan *opcua.PublishNotificationData
	var subscriptionArray []*opcua.Subscription
	var subMap = make(map[uint32]*ua.NodeID)

	for _, value := range nodes {
		if utils.Contains(cfg.NeedSubNodeDisplayName, value.BrowseName) {
			subscription, notifyCh, err := utils.SubscribeOnChangesOfNode(ctx, client, value.NodeID, false)
			if err != nil {
				return nil, nil, nil, err
			}
			notifyChArray = append(notifyChArray, notifyCh)
			subscriptionArray = append(subscriptionArray, subscription)
			subMap[subscription.SubscriptionID] = value.NodeID
		}
	}
	notifyCh := utils.MergeWait(notifyChArray...)
	return notifyCh, subscriptionArray, subMap, nil
}

func monitorChanges(notifyCh <-chan *opcua.PublishNotificationData, subMap map[uint32]*ua.NodeID) {
	timeout := time.After(30 * time.Second)
	for {
		select {
		case <-timeout:
			log.Println("Timeout reached. Exiting.")
			return
		case res := <-notifyCh:
			if res.Error != nil {
				log.Print(res.Error)
				continue
			}
			switch x := res.Value.(type) {
			case *ua.DataChangeNotification:
				for _, item := range x.MonitoredItems {
					data := item.Value.Value.Value()
					log.Printf("MonitoredItem with client handle,  %v = %v", subMap[res.SubscriptionID], data)
				}
			default:
				log.Printf("what's this publish result? %T", res.Value)
			}
		}
	}
}

func closeSubscriptions(ctx context.Context, subArr []*opcua.Subscription) {
	for _, subscription := range subArr {
		err := utils.CancelSubscribe(ctx, subscription)
		if err != nil {
			log.Panic(err)
		}
	}
}

func main() {
	// ГОСПОДЬ КАК-ТО ПОМОГ МНЕ эТО ЗАПУСТИТЬ СПАСИБО ЕМУ ЗА ЭТО НАХУЙ
	ctx := context.Background()
	// парсинг конфига
	cfg, _ := utils.ParseConfig("config.json")
	client, err := setupOPCUAConnection(*cfg)
	if err != nil {
		logrus.Panicf("can't setup connection to OPC UA server: %v", err)
	}
	defer func(ctx context.Context, client *opcua.Client) {
		err := utils.CloseClient(ctx, client)
		if err != nil {

		}
	}(ctx, client)

	mainNodeID, err := getMainNodeID(client, *cfg)
	if err != nil {
		log.Panic(err)
	}

	var nodes []models.NodeDef
	// Получение всех внутренних нод по айдишнику главной
	nodes, err = utils.BrowseAllNodesFromHandler(client, mainNodeID)
	if err != nil {
		log.Panic(err)
	}

	// Подписочки)))
	//var subscriptionArray []*opcua.Subscription
	//var subMap = make(map[uint32]*ua.NodeID)
	notifyCh, subscriptionArray, subMap, err := subscribeToNodes(ctx, client, *cfg, nodes)
	defer closeSubscriptions(ctx, subscriptionArray)
	monitorChanges(notifyCh, subMap)
}

//1. мейн разделить на две функции
// Первая возращает смерженный канал
// Вторая занимается чтением изменений в канале
//2. Сделать маппинг хост - канал чтобы выполнять запросы на удаление ненужного станка
//3. Реализовать тарантул коннекшен и отправку данных в него
//4. Посмотреть в сторону записи в ноду значений для управления
