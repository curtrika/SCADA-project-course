package utils

import (
	"github.com/AlexandrLevkovets/opcua"
	"sync"
)

func MergeWait(cs ...<-chan *opcua.PublishNotificationData) <-chan *opcua.PublishNotificationData {
	out := make(chan *opcua.PublishNotificationData)
	var wg sync.WaitGroup
	wg.Add(len(cs))
	for _, c := range cs {
		go func(c <-chan *opcua.PublishNotificationData) {
			for v := range c {
				out <- v
			}
			wg.Done()
		}(c)
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}
