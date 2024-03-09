package service

import (
	"fmt"
	"context"
	"flag"
	"log"
	"github.com/gopcua/opcua"
	"github.com/gopcua/opcua/debug"
	"github.com/gopcua/opcua/ua"
	"service/internal/config"
	"service/internal/models"

)

type Service interface {
	Echo(number int) string
	Change_value(request *models.Request) string
}

type service struct{}

func NewService(cfg config.Service) (Service, error) {
	return &service{}, nil
}

func (s *service) Echo(number int) string {
	return fmt.Sprintf("%d", number)
}

func (s *service) Change_value(request *models.Request) string {
	var (
		endpoint = flag.String("endpoint", request.Endpoint, "OPC UA Endpoint URL")
		nodeID   = flag.String("node", request.NodeID, "NodeID to read")
		value    = flag.String("value", request.NewValue, "value")
	)

	flag.BoolVar(&debug.Enable, "debug", false, "enable debug logging")
	flag.Parse()
	log.SetFlags(0)

	ctx := context.Background()

	c, err := opcua.NewClient(*endpoint)
	if err != nil {
		log.Panicf("OPC UA Client is not created: %v", err)
	}
	if err := c.Connect(ctx); err != nil {
		log.Panicf("Connect error: %v", err)
	}
	defer c.Close(ctx)

	id, err := ua.ParseNodeID(*nodeID)
	if err != nil {
		log.Panicf("Invalid node id: %v", err)
	}

	v, err := ua.NewVariant(*value)
	if err != nil {
		log.Panicf("Invalid value: %v", err)
	}

	req := &ua.WriteRequest{
		NodesToWrite: []*ua.WriteValue{
			{
				NodeID:      id,
				AttributeID: ua.AttributeIDValue,
				Value: &ua.DataValue{
					EncodingMask: ua.DataValueValue,
					Value:        v,
				},
			},
		},
	}

	resp, err := c.Write(ctx, req)
	if err != nil {
		log.Fatalf("Write failed: %s", err)
	}
	log.Printf("%v", resp.Results[0])

	return "OK"
}
