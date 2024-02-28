package main

import (
	"context"
	"github.com/sirupsen/logrus"
	"web_publisher/internal/api_client"
	"web_publisher/internal/processManager"
	"web_publisher/internal/utils"
)

func main() {
	ginCfg, err := utils.ParseGinConfig("gin_config.json")
	if err != nil {
		logrus.Warnf("can't parse config, exiting..")
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	procManager := processManager.NewProcessManager(ctx)
	apiServer := api_client.NewAPIService(procManager)
	go apiServer.StartAPIV2(ctx, ginCfg)
	logrus.Info("Api started")

	go procManager.ProcessConfiguration(ctx)
	logrus.Info("Monitoring started.")
	logrus.Info("Waiting for shutdown..")
	utils.WaitForShutdown(ctx, cancel)
}

//TODO убрать hardcode url and port for gin server
//TODO tarantool_http_client

/*
TODO
	3 ретрая, sleep на 2 секунды в обогащении конфига через тарантул
	interface configUpdater для имплемента в publisher
	разделение зависимостей


main
	инициализация конфига
	запуск API
		Update Config
			lock
			изменение структуры конфига по тому же эндпоинту
			unlock
			сообщение в канал о том, что поменялся конфиг для паблишера
		Add config
			lock
			Добавление новой конфигурации
			Создание функции cancel для этой горутины
			unlock
			сообщение в канал о том, что поменялся конфиг для паблишера
		Delete config
			lock
			Удаление конфигурации
			Вызов функции cancel для завершения работы горутины
*/
