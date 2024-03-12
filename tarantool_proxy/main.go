package main

import (
	"context"
	"github.com/sirupsen/logrus"
	"scada_tarantool_api/internal"
	"scada_tarantool_api/internal/utils"
)

func main() {
	ginCfg, err := utils.ParseGinConfig("gin_config_prox.json")
	if err != nil {
		logrus.Warn("can't parse config, exiting..")
		return
	}
	tarantoolProxy := internal.NewTarantoolProxy(context.Background())
	tarantoolProxy.Run(ginCfg)
}
