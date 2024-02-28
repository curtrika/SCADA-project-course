package utils

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"publisher_to_tarantool/models"
)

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

// TODO Переписать на отдельную ноду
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
