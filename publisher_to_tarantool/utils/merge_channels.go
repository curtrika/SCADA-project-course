package utils

import (
	"github.com/AlexandrLevkovets/opcua"
	"sync"
)

//func MergeChannels(channels []<-chan *opcua.PublishNotificationData) <-chan *opcua.PublishNotificationData {
//	var wg sync.WaitGroup
//	mergedChannel := make(chan *opcua.PublishNotificationData)
//
//	// Функция для чтения из канала и отправки в объединенный канал
//	merge := func(ch <-chan *opcua.PublishNotificationData) {
//		defer wg.Done()
//		for data := range ch {
//			mergedChannel <- data
//		}
//	}
//
//	// Запускаем горутины для каждого канала
//	wg.Add(len(channels))
//	for _, ch := range channels {
//		go merge(ch)
//	}
//
//	// Горутина для закрытия объединенного канала после завершения всех горутин
//	go func() {
//		wg.Wait()
//		close(mergedChannel)
//	}()
//
//	return mergedChannel
//}

//func MergeChannels(cs ...<-chan *opcua.PublishNotificationData) <-chan *opcua.PublishNotificationData {
//	var wg sync.WaitGroup
//	out := make(chan *opcua.PublishNotificationData)
//
//	// Запускаем горутину для каждого входящего канала, которая копирует значения в единственный исходящий канал.
//	output := func(c <-chan *opcua.PublishNotificationData) {
//		for n := range c {
//			out <- n
//		}
//		wg.Done()
//	}
//	wg.Add(len(cs))
//	for _, c := range cs {
//		go output(c)
//	}
//
//	// Запускаем горутину, чтобы закрыть out после того, как все горутины output завершат работу.
//	go func() {
//		wg.Wait()
//		close(out)
//	}()
//	return out
//}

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
