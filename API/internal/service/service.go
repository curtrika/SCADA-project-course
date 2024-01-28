package service

import (
	"fmt"
	"context"
	"log"
	"github.com/gopcua/opcua"
	"github.com/gopcua/opcua/ua"
	"service/internal/config"
	"service/internal/models"
	"service/internal/utils"
	"time"
)

type Service interface {
	Echo(number int) string
	Add_opc(opcConf *models.OpcConfig ) string
}

type service struct{}

func NewService(cfg config.Service) (Service, error) {
	return &service{}, nil
}

func (s *service) Echo(number int) string {
	return fmt.Sprintf("%d", number)
}

func (s *service) Add_opc(opcConf *models.OpcConfig) string {
	ctx := context.Background()
	opcUaConfiguration := models.OpcUaClientFullConfigc{
		Endpoint: "",
		Policy:   "None",
		Mode:     "None",
		CertFile: "",
		KeyFile:  "",
	}
	opcUaConfiguration.Endpoint = opcConf.Url
	client, err := utils.GetClient(opcUaConfiguration)
	if err != nil {
		// log.Fatal(err)
		return "ошибка 42"
	}
	defer func(client *opcua.Client, ctx context.Context) {
		err := client.Close(ctx)
		if err != nil {

		}
	}(client, ctx)
	needNodeDisplayName := "Для симуляции"
	nodeID, err := utils.GetAllFoldersFromServer(client, needNodeDisplayName)
	if err != nil {
		// log.Fatal(err)
		return "ошибка 54"
	}
	fmt.Println(nodeID.NodeID)
	var nodes []models.NodeDef
	nodes, err = utils.BrowseAllNodesFromHandler(client, nodeID.NodeID)
	if err != nil {
		// log.Fatal(err)
		return "ошибка 61"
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
		// log.Fatal(err)
		return "ошибка 75"
	}
	defer func() {
		// Отмена подписки при завершении работы программы
		err := utils.CanselSubscribe(subscription, ctx)
		if err != nil {
			// log.Fatal(err)
			// return "ошибка 82"
		}
	}()

	// Пример чтения результатов из канала уведомлений в течение некоторого времени
	timeout := time.After(30 * time.Second)
	for {
		select {
		case <-timeout:
			log.Println("Timeout reached. Exiting.")
			return opcConf.Url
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
	return opcConf.Url
}
