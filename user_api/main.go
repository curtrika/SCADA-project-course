package main

import (
	"fmt"
	"github.com/sirupsen/logrus"
	"user_api/internal/models"
	"user_api/internal/service"
	"user_api/internal/utils"
)

func biomBam(cfg *models.ConfigToSend) {
	fmt.Println("BimBIAMSDAASD:", cfg)
}

func main() {
	ginCfg, err := utils.SetupGinConfig()
	configToSendLater := &models.ConfigToSend{}
	if err != nil {
		return
	}
	r := service.SetupGinRouter(configToSendLater)

	address := fmt.Sprintf("%s:%s", ginCfg.Host, ginCfg.Port)
	err = r.Run(address)
	if err != nil {
		logrus.WithError(err).Error("Error setting up Gin router")
	}

}
