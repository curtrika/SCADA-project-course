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
		c.Writer.Header().Set("Content-Type", "application/json")
		var serverConfig models.ServerConfig
		if err := c.ShouldBindJSON(&serverConfig); err != nil {
			c.JSON(http.StatusBadRequest, errorResponse(err))
			return
		}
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

	}
}

func (s *APIService) getProcessName(serverURL, machineName string) (models.ServerConfig, error) {
	// in tarantool: url + machine name
	request := struct {
		ServerURL   string `json:"url_server"`
		MachineName string `json:"machine_name"`
	}{
		ServerURL:   serverURL,
		MachineName: machineName,
	}
	statusCode, response, _ := s.tarantoolApi.Call("/api/config/get_config", request)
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
	statusCode, response, _ := s.tarantoolApi.Call("/api/process/get_process", request)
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

//func HandleUpdateServerV2() func(c *gin.Context) {
//	return func(c *gin.Context) {
//		c.Writer.Header().Set("Content-Type", "application/json")
//
//		var NewConfig models.Config
//
//		if err := c.ShouldBindJSON(&NewConfig); err != nil {
//			c.JSON(http.StatusBadRequest, errorResponse(err))
//			return
//		}
//		fmt.Println(NewConfig)
//		err := cfgUpdater.UpdateServer(&NewConfig)
//		if err != nil {
//			c.JSON(http.StatusInternalServerError, errorResponse(err))
//		}
//		c.JSON(http.StatusOK, gin.H{"message": "Config updated successfully"})
//	}
//}
//
//func HandlerAddServerV2(cfgUpdater *configUpdate.ConfigUpdaterV2) func(c *gin.Context) {
//	return func(c *gin.Context) {
//		c.Writer.Header().Set("Content-Type", "application/json")
//
//		var configToAdd models.Config
//
//		if err := c.ShouldBindJSON(&configToAdd); err != nil {
//			c.JSON(http.StatusBadRequest, errorResponse(err))
//			return
//		}
//		fmt.Println(configToAdd)
//		cfgUpdater.AddServer(&configToAdd)
//		c.JSON(http.StatusOK, gin.H{"message": "New config added successfully"})
//	}
//}
//
//func HandlerDeleteServer(cfgUpdater *configUpdate.ConfigUpdaterV2) func(c *gin.Context) {
//	return func(c *gin.Context) {
//		c.Writer.Header().Set("Content-Type", "application/json")
//
//		var data struct {
//			Endpoint string `json:"Endpoint"`
//		}
//		if err := c.ShouldBindJSON(&data); err != nil {
//			c.JSON(http.StatusBadRequest, errorResponse(err))
//			return
//		}
//		fmt.Println(data.Endpoint)
//		cfgUpdater.DeleteServer(data.Endpoint)
//		c.JSON(http.StatusOK, gin.H{"message": "Config deleted successfully"})
//	}
//}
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
