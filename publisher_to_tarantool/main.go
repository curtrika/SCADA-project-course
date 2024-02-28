package main

import (
	"context"
	"fmt"
	"github.com/AlexandrLevkovets/opcua"
	"log"
	"publisher_to_tarantool/models"
	"publisher_to_tarantool/utils"
)

func main() {
	// ГОСПОДЬ КАК-ТО ПОМОГ МНЕ эТО ЗАПУСТИТЬ СПАСИБО ЕМУ ЗА ЭТО НАХУЙ
	ctx := context.Background()
	// парсинг конфига
	cfg, _ := utils.ParseConfig("config.json")
	// подключение к опс юа серверу
	opcUaConfiguration := models.OpcUaClientFullConfig{
		Endpoint: cfg.Endpoint,
		Policy:   cfg.Policy,
		Mode:     cfg.Mode,
		CertFile: cfg.CertFile,
		KeyFile:  cfg.KeyFile,
	}
	client, err := utils.GetClient(opcUaConfiguration)
	if err != nil {
		log.Panic(err)
	}
	// Заменить на метод из утилс (клиент)
	defer func(client *opcua.Client, ctx context.Context) {
		err := client.Close(ctx)
		if err != nil {

		}
	}(client, ctx)
	// Получение айдишника главной ноды по дисплей нейму
	nodeID, err := utils.GetAllFoldersFromServer(client, cfg.NeedNodeDisplayName)
	if err != nil {
		log.Panic(err)
	}
	fmt.Println(nodeID)
	var nodes []models.NodeDef
	// Получение всех внутренних нод по айдишнику главной
	nodes, err = utils.BrowseAllNodesFromHandler(client, nodeID.NodeID)
	fmt.Println(nodes[0], nodes[1])
	for _, value := range nodes {
		fmt.Printf("Name: %v\n", value.BrowseName)
	}
	//if err != nil {
	//	log.Panic(err)
	//}
	////// Подписочки)))
	var notifyChArray []<-chan *opcua.PublishNotificationData
	var subscriptionArray []*opcua.Subscription
	var subMap = make(map[uint32]string)
	for _, value := range nodes {
		if utils.Contains(cfg.NeedSubNodeDisplayName, value.BrowseName) {
			subscription, notifyCh, err := utils.SubscribeOnChangesOfNode(ctx, client, value.NodeID, false)
			if err != nil {
				log.Panic(err)
			}
			notifyChArray = append(notifyChArray, notifyCh)
			subscriptionArray = append(subscriptionArray, subscription)
			subMap[subscription.SubscriptionID] = value.BrowseName
		}
	}
	//notifyCh := utils.MergeWait(notifyChArray...)
	//defer func() {
	//	for _, subscription := range subscriptionArray {
	//		err := utils.CancelSubscribe(ctx, subscription)
	//		if err != nil {
	//			log.Panic(err)
	//		}
	//	}
	//}()
	//timeout := time.After(30 * time.Second)
	//for {
	//	select {
	//	case <-timeout:
	//		log.Println("Timeout reached. Exiting.")
	//		return
	//	case res := <-notifyCh:
	//		if res.Error != nil {
	//			log.Print(res.Error)
	//			continue
	//		}
	//		switch x := res.Value.(type) {
	//		case *ua.DataChangeNotification:
	//			for _, item := range x.MonitoredItems {
	//				data := item.Value.Value.Value()
	//				log.Printf("MonitoredItem with client handle,  %v = %v", subMap[res.SubscriptionID], data)
	//			}
	//		default:
	//			log.Printf("what's this publish result? %T", res.Value)
	//		}
	//	}
	//}
}

//1. мейн разделить на две функции
// Первая возращает смерженный канал
// Вторая занимается чтением изменений в канале
//2. Сделать маппинг хост - канал чтобы выполнять запросы на удаление ненужного станка
//3. Реализовать тарантул коннекшен и отправку данных в него
//4. Посмотреть в сторону записи в ноду значений для управления
