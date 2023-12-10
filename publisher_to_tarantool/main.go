package main

import (
	"context"
	"fmt"
	"github.com/gopcua/opcua"
	"github.com/gopcua/opcua/ua"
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
	fmt.Println(nodeID.NodeID)
	var nodes []models.NodeDef
	nodes, err = utils.BrowseAllNodesFromHandler(client, nodeID.NodeID)
	if err != nil {
		log.Fatal(err)
	}
	var needNode *ua.NodeID
	for _, values := range nodes {
		if values.BrowseName == "vrTemperatureA" {
			fmt.Println(values.BrowseName)
			needNode = values.NodeID
		}
	}
	fmt.Println(needNode)
	// Создание подписки
	subscription, notifyCh, err := utils.SubscribeOnChangesOfNode(client, needNode, false, ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		// Отмена подписки при завершении работы программы
		err := utils.CanselSubscribe(subscription, ctx)
		if err != nil {
			log.Fatal(err)
		}
	}()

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
				for _, item := range x.MonitoredItems {
					data := item.Value.Value.Value()
					log.Printf("MonitoredItem with client handle %v = %v", item.ClientHandle, data)
				}

			default:
				log.Printf("what's this publish result? %T", res.Value)
			}
		}
	}
}
