package utils

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"scada_tarantool_api/internal/models"
)

func ParseTarantoolConfig(fileName string) (*models.TarantoolCfg, error) {
	relativePath, err := findFile(fileName)
	if err != nil {
		return nil, fmt.Errorf("can't find file, err: %w", err)
	}
	data, err := os.ReadFile(relativePath)
	if err != nil {
		return nil, fmt.Errorf("can't read file, err: %w", err)
	}

	var cfg models.TarantoolCfg
	err = json.Unmarshal(data, &cfg)
	if err != nil {
		return nil, fmt.Errorf("can't unmarshal config, err: %w", err)
	}
	return &cfg, nil
}

func ParseGinConfig(configFileName string) (*models.GinConfig, error) {
	relativePath, err := findFile(configFileName)
	if err != nil {
		return nil, fmt.Errorf("can't find file, err: %w", err)
	}

	data, err := os.ReadFile(relativePath)
	if err != nil {
		return nil, fmt.Errorf("can't read file, err: %w", err)
	}

	var config models.GinConfig
	err = json.Unmarshal(data, &config)
	if err != nil {
		return nil, fmt.Errorf("can't unmarshal config, err: %w", err)
	}

	return &config, nil
}

func findFile(filename string) (string, error) {
	var result string
	err := filepath.Walk("..", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && info.Name() == filename {
			result = path
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if result == "" {
		return "", fmt.Errorf("%s not found in %s", filename, "..")
	}
	return result, nil
}

//func findFile(filename string) (string, error) {
//	result := filepath.Join("config", filename)
//	if _, err := os.Stat(result); err != nil {
//		return "", fmt.Errorf("%s not found in config directory", filename)
//	}
//	return result, nil
//}
