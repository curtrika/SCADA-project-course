package utils

import (
	"context"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

// graceful shutdown doesn't work correctly
// look for data race: 60, 42 lines
//panic: send on closed channel

// WaitForShutdown func for make a graceful shutdown for test
func WaitForShutdown(ctx context.Context, cancel context.CancelFunc) {
	// Ожидание сигнала завершения (например, Ctrl+C)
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
	// Ожидание сигнала завершения (например, Ctrl+C)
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
	// Обработка сигнала завершения (например, Ctrl+C)
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c
	close(c)
}
