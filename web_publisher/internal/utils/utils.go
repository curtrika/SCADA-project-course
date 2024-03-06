package utils

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"web_publisher/internal/models"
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

func ParseConfig(configFileName string) (*models.Config, error) {
	relativePath, err := findFile(configFileName)
	if err != nil {
		log.Panic(err)
	}

	// Читаем файл
	data, err := os.ReadFile(relativePath)
	if err != nil {
		return nil, err
	}

	// Разбираем JSON
	var config models.Config
	err = json.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}

func ParseGinConfig(configFileName string) (*models.GinConfig, error) {
	relativePath, err := findFile(configFileName)
	if err != nil {
		return nil, fmt.Errorf("can't find file, err: %w", err)
	}

	// Читаем файл
	data, err := os.ReadFile(relativePath)
	if err != nil {
		return nil, fmt.Errorf("can't read file, err: %w", err)
	}

	// Разбираем JSON
	var config models.GinConfig
	err = json.Unmarshal(data, &config)
	if err != nil {
		return nil, fmt.Errorf("can't unmarshal config, err: %w", err)
	}

	return &config, nil
}

func Contains(arr []string, str string) bool {
	for _, a := range arr {
		if a == str {
			return true
		}
	}
	return false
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

func KeysToSlice(m map[string]reflect.Type) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func RemoveColon(s string) string {
	return strings.Replace(s, ":", "", -1)
}
