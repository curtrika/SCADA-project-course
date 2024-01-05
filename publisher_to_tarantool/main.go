package main

import (
	"context"
	"fmt"
	"github.com/AlexandrLevkovets/opcua"
	"github.com/AlexandrLevkovets/opcua/ua"
	"log"
	"publisher_to_tarantool/models"
	"publisher_to_tarantool/utils"
	"time"
)

func main() {
	// ГОСПОДЬ КАК-ТО ПОМОГ МНЕ эТО ЗАПУСТИТЬ СПАСИБО ЕМУ ЗА ЭТО НАХУЙ
	ctx := context.Background()
	opcUaConfiguration := models.OpcUaClientFullConfigc{
		Endpoint: "localhost:49875",
		Policy:   "None",
		Mode:     "None",
		CertFile: "",
		KeyFile:  "",
	}
	client, err := utils.GetClient(opcUaConfiguration)
	if err != nil {
		log.Fatal(err)
	}
	defer func(client *opcua.Client, ctx context.Context) {
		err := client.Close(ctx)
		if err != nil {

		}
	}(client, ctx)
	needNodeDisplayName := "Для симуляции"
	nodeID, err := utils.GetAllFoldersFromServer(client, needNodeDisplayName)
	if err != nil {
		log.Fatal(err)
	}
	//fmt.Println(nodeID.NodeID)
	var nodes []models.NodeDef
	nodes, err = utils.BrowseAllNodesFromHandler(client, nodeID.NodeID)
	if err != nil {
		log.Fatal(err)
	}
	var notifyCh <-chan *opcua.PublishNotificationData
	var subscriptionArray []models.SubscribtionMap
	for _, value := range nodes {
		if value.BrowseName == "vrLevelA" {
			var subscription *opcua.Subscription
			subscription, notifyCh, err = utils.SubscribeOnChangesOfNode(client, value.NodeID, false, ctx)
			if err != nil {
				log.Fatal(err)
			}
			subscriptionArray = append(subscriptionArray, models.SubscribtionMap{Subscribtion: subscription, NodeID: value.NodeID})
		}
	}
	//notifyCh := utils.MergeWait(notifyChArray...)
	defer func() {
		for _, subscription := range subscriptionArray {
			// Отмена подписки при завершении работы программы
			err := utils.CanselSubscribe(subscription.Subscribtion, ctx)
			if err != nil {
				log.Fatal(err)
			}
		}
	}()
	//var values []*opcua.MonitoredItem
	//for _, value := range subscription.Items {
	//	values = append(values, value)
	//}
	//log.Print(len(arrayNode))
	//for _, node := range values {
	//	if node.Res.MonitoredItemID == 6 {
	//		log.Print(node.Res.MonitoredItemID)
	//		log.Print(node.Req.ItemToMonitor.NodeID) //ns=3;s=2C59479BA740
	//	}
	//}
	//log.Print(values[0].Res.MonitoredItemID)
	//log.Print(values[0].Req.ItemToMonitor.NodeID)
	// Пример чтения результатов из канала уведомлений в течение некоторого времени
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
				//var test *ua.DataChangeNotification
				//test1, err := jsoniter.Marshal(res.Value)
				//if err != nil {
				//	log.Fatal(err)
				//}
				//err = jsoniter.Unmarshal(test1, test)
				//if err != nil {
				//	log.Fatal(err)
				//}
				var test []error
				for _, item := range x.MonitoredItems {
					data := item.Value.Value.Value()
					test = append(test, fmt.Errorf("MonitoredItem with client handle,  %v = %v", item.ClientHandle, data))
					log.Printf("MonitoredItem with client handle,  %v = %v", item.ClientHandle, data)
				}
				log.Println(len(x.MonitoredItems))
				log.Println("КОНЕЦ ГОВНА")
				log.Println(len(test))
			default:
				log.Printf("what's this publish result? %T", res.Value)
			}
		}
	}
}
