package OPC

import (
	"context"
	"errors"
	"fmt"
	"github.com/AlexandrLevkovets/opcua"
	"github.com/AlexandrLevkovets/opcua/id"
	"github.com/AlexandrLevkovets/opcua/ua"
	"github.com/sirupsen/logrus"
	"log"
	"reflect"
	"web_publisher/internal/models"
	"web_publisher/internal/utils"
)

func cancelSubscribe(ctx context.Context, sub *opcua.Subscription) error {
	err := sub.Cancel(ctx)
	if err != nil {
		return fmt.Errorf("can't close subscribe, err: %w", err)
	}
	return nil
}

func CloseSubscriptions(ctx context.Context, subArr []*opcua.Subscription) {
	for _, subscription := range subArr {
		err := cancelSubscribe(ctx, subscription)
		if err != nil {
			logrus.Warnf("can't cancel subscription %v, err: %v", subscription, err)
			return
		}
	}
}

func subscribeOnChangesOfNode(ctx context.Context, c *opcua.Client, nodeID *ua.NodeID, event bool) (*opcua.Subscription, <-chan *opcua.PublishNotificationData, error) {
	notifyCh := make(chan *opcua.PublishNotificationData)

	sub, err := c.Subscribe(ctx, &opcua.SubscriptionParameters{
		Interval: opcua.DefaultSubscriptionInterval,
	}, notifyCh)
	if err != nil {
		return nil, nil, fmt.Errorf("can't subscribe on changes of node %v, err: %w", nodeID, err)
	}
	log.Printf("Created subscription with parseNodeID %v", sub.SubscriptionID)
	var parseNodeIds []*ua.NodeID
	parseNodeID, err := ua.ParseNodeID(nodeID.String())
	if err != nil {
		return nil, nil, fmt.Errorf("can't parse node ID, err: %v", err)
	}
	parseNodeIds = append(parseNodeIds, parseNodeID)

	var miCreateRequests []*ua.MonitoredItemCreateRequest
	var _ []string
	if event {
		for _, value := range parseNodeIds {
			miCreateRequest, _ := eventRequest(value)
			miCreateRequests = append(miCreateRequests, miCreateRequest)
		}
	} else {
		for _, value := range parseNodeIds {
			miCreateRequests = append(miCreateRequests, valueRequest(value))
		}
	}
	res, err := sub.Monitor(ctx, ua.TimestampsToReturnBoth, miCreateRequests...)
	if err != nil || !errors.Is(res.Results[0].StatusCode, ua.StatusOK) {
		return nil, nil, fmt.Errorf("unknown statuscode, err: %w", err)
	}
	return sub, notifyCh, nil
}

func SubscribeToNodes(ctx context.Context, client *opcua.Client, NeedSubNodeDisplayNameMap map[string]reflect.Type, nodes []models.NodeDef) (<-chan *opcua.PublishNotificationData, []*opcua.Subscription, map[uint32]string, error) {
	var notifyChArray []<-chan *opcua.PublishNotificationData
	var subscriptionArray []*opcua.Subscription
	//var subMap = make(map[uint32]*ua.NodeID)
	var subMap = make(map[uint32]string)
	// KeysToSlice необходим, чтобы получить слайс тех нод, на которые мы подписываемся
	// из структуры, полученной из тарантула (промапленной)
	keys, _ := utils.KeysToSlice(NeedSubNodeDisplayNameMap)
	for _, value := range nodes {
		if utils.Contains(keys, value.BrowseName) {
			subscription, notifyCh, err := subscribeOnChangesOfNode(ctx, client, value.NodeID, false)
			if err != nil {
				logrus.Warnf("got error while subscribing to nodes")
				return nil, nil, nil, err
			}
			notifyChArray = append(notifyChArray, notifyCh)
			subscriptionArray = append(subscriptionArray, subscription)
			subMap[subscription.SubscriptionID] = value.BrowseName
		}
	}
	notifyCh := utils.MergeWait(notifyChArray...)
	return notifyCh, subscriptionArray, subMap, nil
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
