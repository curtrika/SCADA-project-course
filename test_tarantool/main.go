package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/sirupsen/logrus"
	"os"
	"path/filepath"
	"test_tarantool/internal/models"
	"test_tarantool/internal/tarantool_db_client"
	"test_tarantool/internal/tarantool_http_client"
)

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

// TODO wrap errors and add logrus
func parseTarantoolConfig(fileName string) (*models.TarantoolCfg, error) {
	relativePath, err := findFile(fileName)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(relativePath)
	if err != nil {
		return nil, err
	}

	var cfg models.TarantoolCfg
	err = json.Unmarshal(data, &cfg)
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

func getTarantoolData(functionName string, space interface{}) {
	var data struct {
		Body string `msgpack:"body"`
	}
	ctx := context.Background()
	tarantoolAnyConf, _ := parseTarantoolConfig("tarantool_conn_any.json")
	tarWrap := tarantool_db_client.GetTarantoolDBClientByKey(ctx, *tarantoolAnyConf)

	err := tarWrap.CallWithOutput(functionName, []interface{}{}, &[]interface{}{&data})
	if err != nil {
		fmt.Println(err)
	}
	err = json.Unmarshal(json.RawMessage(data.Body), &space)
	if err != nil {
		logrus.Warnf("can't unmarshal data, err: %w", err)
	}
	fmt.Println(space)
}

type roleRequest struct {
	RoleName string `json:"role" msgpack:"role"`
}

func requestTarantool(request roleRequest) {
	ctx := context.Background()
	tarantolAnyConf, _ := parseTarantoolConfig("tarantool_api.json")

	tarantoolHttpCli := tarantool_http_client.GetTarantoolHTTPClient(ctx, *tarantolAnyConf)
	// Маршалинг данных в JSON

	statusCode, resp, _ := tarantoolHttpCli.Call("/api/roles/add_role", request)
	switch statusCode {
	case 422:
		logrus.Warnf("error 422")
	case 400:
		logrus.Warnf("error 400")
	default:
		logrus.Debug("success")
	}
	fmt.Println(string(resp))
}

func main() {
	const funcName = "roles.GetAllRoles"
	//
	var users []models.RolesSpace
	getTarantoolData(funcName, users)
	//var roles []models.RolesSpace
	//const requestFunc = "roles.AddRole"
	request := roleRequest{RoleName: "sssss"}
	requestTarantool(request)
}
