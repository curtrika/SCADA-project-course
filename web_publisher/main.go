package main

import (
	"context"
	"fmt"
	"github.com/sirupsen/logrus"
	"web_publisher/internal/api"
	"web_publisher/internal/configUpdate"
	"web_publisher/internal/models"
	"web_publisher/internal/publisher"
	"web_publisher/internal/utils"
)

func main() {
	cfgUpdater := configUpdate.NewConfigUpdaterV2()
	var cfg *models.Config
	cfg, err := utils.ParseConfig("config.json")
	if err != nil {
		logrus.Warnf("can't parse config, exiting..")
		return
	}
	tarantoolLeaderConf, _ := utils.ParseTarantoolConfig("tarantool_conn_leader.json")
	tarantoolAnyConf, _ := utils.ParseTarantoolConfig("tarantool_conn_any.json")
	fmt.Println(tarantoolAnyConf)
	fmt.Println(tarantoolLeaderConf)
	// Установка начальной конфигурации
	cfgUpdater.AddConfig(cfg)
	go api.StartAPI(cfgUpdater)
	logrus.Info("Api started")
	ctx, cancel := context.WithCancel(context.Background())
	go publisher.ProcessConfiguration(ctx, cfgUpdater)

	logrus.Info("Monitoring started.")
	logrus.Info("Waiting for shutdown..")
	utils.WaitForShutdown(ctx, cancel)
}

//TODO убрать hardcode url and port for gin server
//TODO tarantool_http_client
/* TODO 3 ретрая, sleep на 2 секунды в обогащении конфига через тарантул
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
