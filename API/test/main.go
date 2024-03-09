package main

import (
	"context"
	"github.com/AlexandrLevkovets/opcua/ua"
	"log"
	"service/internal/OPC"
)

func main() {
	var (
	//endpoint = flag.String("endpoint", request.Endpoint, "OPC UA Endpoint URL")
	//nodeID = flag.String("node", "", "NodeID to read")
	//value  = flag.String("value", request.NewValue, "value")
	)
	endpoint := "localhost:49875"
	nodeID := "ns=3;s=2C59479BA738"
	value := int64(1)
	//
	//flag.BoolVar(&debug.Enable, "debug", false, "enable debug logging")
	//flag.Parse()
	//log.SetFlags(0)

	ctx := context.Background()

	//log.Printf("got request, endpoint: %v, node: %v, val:%v", , request.NodeID, request.NewValue)

	client, err := OPC.SetupOPCUAConnection(endpoint)
	defer client.Close(ctx)

	id, err := ua.ParseNodeID(nodeID)
	if err != nil {
		log.Panicf("Invalid node id: %v", err)
	}
	v, err := ua.NewVariant(value)
	if err != nil {
		log.Panicf("Invalid value: %v", err)
	}
	log.Printf("got client %v, got id %v got v %v", client, id, v)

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

	resp, err := client.Write(ctx, req)
	if err != nil {
		log.Fatalf("Write failed: %s", err)
	}
	log.Printf("%v", resp.Results[0])
}
