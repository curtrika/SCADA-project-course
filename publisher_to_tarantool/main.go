package main

import (
	"context"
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
	var notifyChArray []<-chan *opcua.PublishNotificationData
	var subscriptionArray []*opcua.Subscription
	var subMap = make(map[uint32]*ua.NodeID)
	for _, value := range nodes {
		subscription, notifyCh, err := utils.SubscribeOnChangesOfNode(client, value.NodeID, false, ctx)
		if err != nil {
			log.Fatal(err)
		}
		notifyChArray = append(notifyChArray, notifyCh)
		subscriptionArray = append(subscriptionArray, subscription)
		subMap[subscription.SubscriptionID] = value.NodeID
	}
	notifyCh := utils.MergeWait(notifyChArray...)
	defer func() {
		for _, subscription := range subscriptionArray {
			// Отмена подписки при завершении работы программы
			err := utils.CanselSubscribe(subscription, ctx)
			if err != nil {
				log.Fatal(err)
			}
		}
	}()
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
