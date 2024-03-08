package main

import (
	"fmt"
	"github.com/sirupsen/logrus"
	"scada_tarantool_api/internal/utils"
)

func main() {
	ginCfg, err := utils.ParseGinConfig("gin_config.json")
	if err != nil {
		logrus.Panicf("can't parse config, exiting..")
		return
	}
	fmt.Println(ginCfg)
	fmt.Println("test github")
}
