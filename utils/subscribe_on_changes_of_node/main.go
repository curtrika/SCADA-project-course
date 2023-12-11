package main

import (
	"context"
	"fmt"
	"github.com/gopcua/opcua"
	"github.com/gopcua/opcua/id"
	"github.com/gopcua/opcua/ua"
	"log"
	"time"
	"utils/browse_all_nodes_from_folder"
	"utils/get_all_folders"
	"utils/make_client"
	"utils/models"
)

func canselSubscribe(sub *opcua.Subscription, ctx context.Context) error {
	err := sub.Cancel(ctx)
	if err != nil {
		return err
	}
	return nil
}

func subscribeOnChangesOfNode(c *opcua.Client, nodeID *ua.NodeID, event bool, ctx context.Context) (*opcua.Subscription, <-chan *opcua.PublishNotificationData, error) {

	notifyCh := make(chan *opcua.PublishNotificationData)

	sub, err := c.Subscribe(ctx, &opcua.SubscriptionParameters{
		Interval: opcua.DefaultSubscriptionInterval,
	}, notifyCh)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Created subscription with parseNodeID %v", sub.SubscriptionID)

	parseNodeID, err := ua.ParseNodeID(nodeID.String())
	if err != nil {
		log.Fatal(err)
	}

	var miCreateRequest *ua.MonitoredItemCreateRequest
	var _ []string
	if event {
		miCreateRequest, _ = eventRequest(parseNodeID)
	} else {
		miCreateRequest = valueRequest(parseNodeID)
	}
	res, err := sub.Monitor(ctx, ua.TimestampsToReturnBoth, miCreateRequest)
	if err != nil || res.Results[0].StatusCode != ua.StatusOK {
		log.Fatal(err)
	}

	return sub, notifyCh, nil
}

func valueRequest(nodeID *ua.NodeID) *ua.MonitoredItemCreateRequest {
	handle := uint32(42)
	return opcua.NewMonitoredItemCreateRequestWithDefaults(nodeID, ua.AttributeIDValue, handle)
}

func eventRequest(nodeID *ua.NodeID) (*ua.MonitoredItemCreateRequest, []string) {
	fieldNames := []string{"EventId", "EventType", "Severity", "Time", "Message"}
	selects := make([]*ua.SimpleAttributeOperand, len(fieldNames))

	for i, name := range fieldNames {
		selects[i] = &ua.SimpleAttributeOperand{
			TypeDefinitionID: ua.NewNumericNodeID(0, id.BaseEventType),
			BrowsePath:       []*ua.QualifiedName{{NamespaceIndex: 0, Name: name}},
			AttributeID:      ua.AttributeIDValue,
		}
	}

	wheres := &ua.ContentFilter{
		Elements: []*ua.ContentFilterElement{
			{
				FilterOperator: ua.FilterOperatorGreaterThanOrEqual,
				FilterOperands: []*ua.ExtensionObject{
					{
						EncodingMask: 1,
						TypeID: &ua.ExpandedNodeID{
							NodeID: ua.NewNumericNodeID(0, id.SimpleAttributeOperand_Encoding_DefaultBinary),
						},
						Value: ua.SimpleAttributeOperand{
							TypeDefinitionID: ua.NewNumericNodeID(0, id.BaseEventType),
							BrowsePath:       []*ua.QualifiedName{{NamespaceIndex: 0, Name: "Severity"}},
							AttributeID:      ua.AttributeIDValue,
						},
					},
					{
						EncodingMask: 1,
						TypeID: &ua.ExpandedNodeID{
							NodeID: ua.NewNumericNodeID(0, id.LiteralOperand_Encoding_DefaultBinary),
						},
						Value: ua.LiteralOperand{
							Value: ua.MustVariant(uint16(0)),
						},
					},
				},
			},
		},
	}

	filter := ua.EventFilter{
		SelectClauses: selects,
		WhereClause:   wheres,
	}

	filterExtObj := ua.ExtensionObject{
		EncodingMask: ua.ExtensionObjectBinary,
		TypeID: &ua.ExpandedNodeID{
			NodeID: ua.NewNumericNodeID(0, id.EventFilter_Encoding_DefaultBinary),
		},
		Value: filter,
	}

	handle := uint32(42)
	req := &ua.MonitoredItemCreateRequest{
		ItemToMonitor: &ua.ReadValueID{
			NodeID:       nodeID,
			AttributeID:  ua.AttributeIDEventNotifier,
			DataEncoding: &ua.QualifiedName{},
		},
		MonitoringMode: ua.MonitoringModeReporting,
		RequestedParameters: &ua.MonitoringParameters{
			ClientHandle:     handle,
			DiscardOldest:    true,
			Filter:           &filterExtObj,
			QueueSize:        10,
			SamplingInterval: 1.0,
		},
	}

	return req, fieldNames
}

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
	client, err := make_client.GetClient(opcUaConfiguration)
	if err != nil {
		log.Fatal(err)
	}
	defer func(client *opcua.Client, ctx context.Context) {
		err := client.Close(ctx)
		if err != nil {

		}
	}(client, ctx)
	needNodeDisplayName := "Для симуляции"
	nodeID, err := get_all_folders.GetAllFoldersFromServer(client, needNodeDisplayName)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(nodeID.NodeID)
	var nodes []models.NodeDef
	nodes, err = browse_all_nodes_from_folder.BrowseAllNodesFromHandler(client, nodeID.NodeID)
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
	subscription, notifyCh, err := subscribeOnChangesOfNode(client, needNode, false, ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		// Отмена подписки при завершении работы программы
		err := canselSubscribe(subscription, ctx)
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
