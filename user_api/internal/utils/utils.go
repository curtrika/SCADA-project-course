package utils

import (
	"encoding/json"
	"github.com/sirupsen/logrus"
	"os"
	"user_api/internal/models"
)

func SetupGinConfig() (*models.GinConfig, error) {
	var cfg models.GinConfig

	configFile, err := os.Open("./config/config.json")
	if err != nil {
		logrus.WithError(err).Error("Error opening config file")
		return nil, err
	}
	defer func() {
		if err := configFile.Close(); err != nil {
			logrus.WithError(err).Error("Error closing config file")
		}
	}()

	jsonParser := json.NewDecoder(configFile)
	if err = jsonParser.Decode(&cfg); err != nil {
		logrus.WithError(err).Error("Error decoding config file")
		return nil, err
	}

	return &cfg, nil
}
