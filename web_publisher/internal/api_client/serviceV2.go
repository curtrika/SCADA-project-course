package api_client

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"net/http"
	"reflect"
	opcClient "web_publisher/internal/OPC"
	"web_publisher/internal/models"
	"web_publisher/internal/processManager"
	"web_publisher/internal/tarantool_http_client"
)

type APIService struct {
	processManager *processManager.ProcessManager
	tarantoolApi   tarantool_http_client.TarantoolHTTPClient
	ReflectMap     map[string]reflect.Type
}

func NewAPIService(pm *processManager.ProcessManager) *APIService {
	ctx := context.Background()
	tarantoolAPi := tarantool_http_client.GetTarantoolHTTPClient("tarantool_api.json")(ctx)
	return &APIService{
		processManager: pm,
		tarantoolApi:   tarantoolAPi,
		ReflectMap:     make(map[string]reflect.Type),
	}
}
func errorResponse(err error) gin.H {
	return gin.H{"error": err}
}

func (s *APIService) AddServerConfig(ctx context.Context) func(c *gin.Context) {
	return func(c *gin.Context) {
		var serverConfig models.ServerConfig
		if err := c.ShouldBindJSON(&serverConfig); err != nil {
			c.JSON(http.StatusBadRequest, errorResponse(err))
			return
		}
		// ! Вынести в отдельную функцию для удобства Updat'а
		serverConfig, _ = s.getProcessName(serverConfig.ServerURL, serverConfig.MachineName)
		processConfig, _ := s.getProcessConfig(serverConfig.ProcessName)
		s.ReflectMap = s.makeModel(processConfig.NodesNames)
		message := models.MessageToCommunicate{
			MachineConfig: models.MachineConfig{
				ServerConfig:  serverConfig,
				ProcessConfig: processConfig,
			},
			MapAny: s.ReflectMap,
		}
		fmt.Printf("Got MapAny to send: %v\n", s.ReflectMap)
		fmt.Println(message)
		s.processManager.StartProcess(ctx, &models.MachineConfig{ServerConfig: serverConfig, ProcessConfig: processConfig})
		s.processManager.UpdChan <- message
		logrus.Info("message sent")
		c.JSON(http.StatusOK, gin.H{"message": "server config added"})
	}
}

func (s *APIService) UpdateServerConfig(ctx context.Context) func(c *gin.Context) {
	return func(c *gin.Context) {
		// ? Логика работы:
		// ? 	Прилетела старая урла
		// * 	1. Удалить старый клиент + закрыть коннект по старому ключу
		// * 	2. Завести новый ключ
		// * 	3. Обогатиться названием процесса
		// * 	4. Получить конфиг процесса
		// * 	5. Запустить StartProcess

		newServerConfig := struct {
			models.ServerConfig
			ServerURLOld   string `json:"url_server_old"`
			MachineNameOld string `json:"machine_name_old"`
		}{}
		if err := c.ShouldBindJSON(&newServerConfig); err != nil {
			c.JSON(http.StatusBadRequest, errorResponse(err))
			return
		}
		// * 1. Start
		deleteEndpoint := newServerConfig.ServerURLOld + newServerConfig.MachineNameOld
		err := opcClient.CloseClient(ctx, s.processManager.Processes[deleteEndpoint].OPCClient)
		if err != nil {
			logrus.Warnf("can't close client, err: %v", err)
			c.JSON(http.StatusBadRequest, errorResponse(err))
		}
		logrus.Info("Clients closed")
		s.processManager.Mu.Lock()
		delete(s.processManager.Processes, deleteEndpoint)
		delete(s.processManager.CurrentConfigs, deleteEndpoint)
		s.processManager.Mu.Unlock()
		// * 1. End

		// ? ----------------------

		// * 2.Start
		serverConfig, _ := s.getProcessName(newServerConfig.ServerURL, newServerConfig.MachineName)
		processConfig, _ := s.getProcessConfig(serverConfig.ProcessName)
		s.ReflectMap = s.makeModel(processConfig.NodesNames)
		message := models.MessageToCommunicate{
			MachineConfig: models.MachineConfig{
				ServerConfig:  serverConfig,
				ProcessConfig: processConfig,
			},
			MapAny: s.ReflectMap,
		}
		// * 2. End

		// ? ----------------------
		//fmt.Printf("Got MapAny to send: %v\n", s.ReflectMap)
		//fmt.Println(message)
		// * 3. 4. Start
		s.processManager.StartProcess(ctx, &models.MachineConfig{ServerConfig: serverConfig, ProcessConfig: processConfig})
		s.processManager.UpdChan <- message
		logrus.Info("message sent")

		c.JSON(http.StatusOK, gin.H{"message": "Config updated successfully"})
	}
}

func (s *APIService) DeleteServerConfig(_ context.Context) func(c *gin.Context) {
	return func(c *gin.Context) {
		// ! удалить сервер конфиг затем процесс
		// * Прилетает "url_server", "machine_name"
		// ? Логика работы:
		// *	1.	Собираем endpoint to delete
		// ! 	2.	Если удаляем тачку
		// !	3.	Если да, закрываем коннект и удаляем все конфиги + процесс
		// ! 	4. Если нет, то где-то лопнул один гошник
		delCfg := struct {
			ServerURL   string `json:"url_server"`
			MachineName string `json:"machine_name"`
		}{}
		if err := c.ShouldBindJSON(&delCfg); err != nil {
			c.JSON(http.StatusBadRequest, errorResponse(err))
			return
		}

		deleteEndpoint := delCfg.ServerURL + delCfg.MachineName
		if proc, exists := s.processManager.Processes[deleteEndpoint]; exists {
			err := opcClient.CloseClient(context.Background(), proc.OPCClient)
			if err != nil {
				logrus.Warnf("Error closing client for host %s: %v", deleteEndpoint, err)
			}
		}
		s.processManager.Mu.Lock()
		delete(s.processManager.Processes, deleteEndpoint)
		delete(s.processManager.CurrentConfigs, deleteEndpoint)
		s.processManager.Mu.Unlock()
		c.JSON(http.StatusNoContent, gin.H{"message": "server cfg deleted"})
	}
}

//
//func HandlerGetServer(cfgUpdater *configUpdate.ConfigUpdaterV2) func(c *gin.Context) {
//	return func(c *gin.Context) {
//		c.Writer.Header().Set("Content-Type", "application/json")
//
//		var data struct {
//			Endpoint string `json:"Endpoint"`
//		}
//		if err := c.ShouldBindJSON(&data); err != nil {
//			c.JSON(http.StatusBadRequest, errorResponse(err))
//		}
//		cfgForEndpoint, err := cfgUpdater.GetServer(data.Endpoint)
//		if err != nil {
//			// return nothing
//			c.JSON(http.StatusInternalServerError, errorResponse(err))
//			return
//		}
//		c.JSON(http.StatusOK, cfgForEndpoint)
//	}
//}
//
//func HandlerGetAllServer(cfgUpdater *configUpdate.ConfigUpdaterV2) func(c *gin.Context) {
//	return func(c *gin.Context) {
//		c.Writer.Header().Set("Content-Type", "application/json")
//
//		cfgs := cfgUpdater.GetAllServer()
//
//		c.JSON(http.StatusOK, cfgs)
//	}
//}

func (s *APIService) getProcessName(serverURL, machineName string) (models.ServerConfig, error) {
	// in tarantool: url + machine name
	request := struct {
		ServerURL   string `json:"url_server"`
		MachineName string `json:"machine_name"`
	}{
		ServerURL:   serverURL,
		MachineName: machineName,
	}
	statusCode, response, err := s.tarantoolApi.Call("/api/config/get_config", request)
	if err != nil {
		return models.ServerConfig{}, err
	}
	switch statusCode {
	case 402:
		logrus.Warnf("empty url_server or machine name")
		return models.ServerConfig{}, nil
	default:
		var data []models.ServerConfig
		err := json.Unmarshal(response, &data)
		if err != nil {
			logrus.Warnf("can't unmarshal, error: %v", err)
			return models.ServerConfig{}, err
		}
		return data[0], nil
	}
}

func (s *APIService) getProcessConfig(processName string) (models.ProcessConfig, error) {
	request := struct {
		ProcessName string `json:"process_name"`
	}{
		ProcessName: processName,
	}
	statusCode, response, err := s.tarantoolApi.Call("/api/process/get_process", request)
	if err != nil {
		return models.ProcessConfig{}, err
	}
	switch statusCode {
	case 402:
		logrus.Warnf("empty process")
		return models.ProcessConfig{}, nil
	default:
		var data []models.ProcessConfig
		err := json.Unmarshal(response, &data)
		if err != nil {
			logrus.Warnf("failed to unmarshal process, error: %v", err)
			return models.ProcessConfig{}, err
		}
		return data[0], nil
	}
}

func (s *APIService) makeModel(requestMap map[string]string) map[string]reflect.Type {
	apiResponse := requestMap
	dynamicType := reflect.StructOf([]reflect.StructField{})
	fields := make([]reflect.StructField, 0, len(apiResponse))

	for fieldName, fieldType := range requestMap {
		var typeOfField reflect.Type

		switch fieldType {
		case "integer":
			typeOfField = reflect.TypeOf(0)
		case "string":
			typeOfField = reflect.TypeOf("")
		case "number":
			typeOfField = reflect.TypeOf(0.0)
		case "boolean":
			typeOfField = reflect.TypeOf(false)
		default:
			continue
		}
		fieldNameLowCase := cases.Title(language.English)
		fieldNameHighCase := fieldNameLowCase.String(fieldName)
		field := reflect.StructField{
			Name: fieldNameHighCase,
			Type: typeOfField,
			Tag:  reflect.StructTag(fmt.Sprintf(`json:"%s" msgpack:"%s"`, fieldName, fieldName)),
		}
		fields = append(fields, field)

	}
	dynamicType = reflect.StructOf(fields)

	instance := reflect.New(dynamicType).Elem()
	fieldMap := make(map[string]reflect.Type)
	for i := 0; i < instance.NumField(); i++ {
		field := instance.Type().Field(i)
		jsonTag := field.Tag.Get("json")
		fieldMap[jsonTag] = field.Type
	}

	return fieldMap
}
