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
		logrus.Panicf("can't parse config, exiting..")
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	procManager := processManager.NewProcessManager(ctx)
	apiServer := api_client.NewAPIService(procManager)
	go apiServer.StartAPIV2(ctx, ginCfg)
	logrus.Infof("Api started: host %v, port %v", ginCfg.Host, ginCfg.Port)

	go procManager.ProcessConfiguration(ctx)
	logrus.Info("Monitoring started")
	logrus.Info("Waiting for shutdown..")
	utils.WaitForShutdown(ctx, cancel)
}

/*
TODO
	3 ретрая, sleep на 2 секунды в обогащении конфига через тарантул
*/
