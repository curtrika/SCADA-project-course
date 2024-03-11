package utils

import (
	"context"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

func WaitForShutdown(ctx context.Context, cancel context.CancelFunc) {
	shutdownCh := make(chan struct{})
	go func() {
		var wg sync.WaitGroup
		wg.Add(1)
		signalChan := make(chan struct{})
		go func() {
			defer wg.Done()
			waitForSignal(signalChan)
		}()
		select {
		case <-ctx.Done():
			log.Println("Received signal. Shutting down...")
			cancel() // Отмена контекста для остановки горутин
		}
		wg.Wait()
		close(shutdownCh)
	}()
	<-shutdownCh
}

func waitForSignal(signalCh chan struct{}) {
	s := make(chan struct{})
	closeSignal := make(chan struct{})
	go func() {
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			handleSignal()
		}()
		select {
		case <-s:
			close(closeSignal)
			wg.Wait()
			close(signalCh)
		}
	}()
	<-closeSignal
}

func handleSignal() {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c
	close(c)
}
