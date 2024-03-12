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
	request := struct {
		RoleName string `json:"role" msgpack:"role"`
	}{
		RoleName: "ssss",
	}
	bytes, _ := json.Marshal(request)
	err := tarWrap.CallWithOutput(functionName, []interface{}{bytes}, &[]interface{}{&data})
	if err != nil {
		logrus.Warnf("can't get data")
	}

	err = json.Unmarshal(json.RawMessage(data.Body), &space)
	if err != nil {
		logrus.Warnf("can't unmarshal data, err: %v", err)
	}

}

type roleRequest struct {
	RoleName string `json:"role" msgpack:"role"`
}

func requestTarantool(request roleRequest) {
	ctx := context.Background()
	tarantolAnyConf, _ := parseTarantoolConfig("tarantool_api2.json")
	tarantoolHttpCli := tarantool_http_client.GetTarantoolHTTPClient(ctx, *tarantolAnyConf)
	statusCode, resp, _ := tarantoolHttpCli.Call("/api/roles/get_all_roles", struct{}{})
	fmt.Println(statusCode, resp)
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
	//const getFunctionName = "roles.AddRole"
	//var users []models.RolesSpace
	//getTarantoolData(getFunctionName, users)

	request := roleRequest{RoleName: "sssss"}
	requestTarantool(request)
}
