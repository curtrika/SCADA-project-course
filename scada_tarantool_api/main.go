package main

import (
	"context"
	"github.com/sirupsen/logrus"
	"scada_tarantool_api/internal"
	"scada_tarantool_api/internal/utils"
)

func main() {
	ginCfg, err := utils.ParseGinConfig("gin_config.json")
	if err != nil {
		logrus.Panicf("can't parse config, exiting..")
	}
	tarantoolProxy := internal.NewTarantoolProxy(context.Background())
	tarantoolProxy.Run(ginCfg)
}
