package service

import (
	"github.com/AlexandrLevkovets/opcua"
	"github.com/AlexandrLevkovets/opcua/ua"
	"log"
	"time"
)

func MonitorChanges(notifyCh <-chan *opcua.PublishNotificationData, subMap map[uint32]*ua.NodeID) {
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
