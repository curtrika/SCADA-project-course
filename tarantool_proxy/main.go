package main

import (
 "context"
 "scada_tarantool_api/internal"
 "scada_tarantool_api/internal/models"
)

func main() {
 //ginCfg, err := utils.ParseGinConfig("gin_config.json")
 //if err != nil {
 // logrus.Warn("can't parse config, exiting..")
 // return
 //}
 tarantoolProxy := internal.NewTarantoolProxy(context.Background())
 ginCfg := models.GinConfig{
  Host: "localhost",
  Port: "8082",
 }
 tarantoolProxy.Run(&ginCfg)
}