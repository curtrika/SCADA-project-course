package processManager

import (
	"context"
	"fmt"
	"github.com/AlexandrLevkovets/opcua"
	"github.com/AlexandrLevkovets/opcua/ua"
	"github.com/sirupsen/logrus"
	"log"
	"reflect"
	"strings"
	"sync"
	"time"
	opcClient "web_publisher/internal/OPC"
	"web_publisher/internal/models"
	"web_publisher/internal/tarantool_db_client"
	"web_publisher/internal/tarantool_http_client"
	"web_publisher/internal/utils"
)

type ProcessManager struct {
	tarantoolLeader tarantool_db_client.TarantoolDBClient
	tarantoolApi    tarantool_http_client.TarantoolHTTPClient
	Mu              sync.Mutex
	CurrentConfigs  map[string]*models.MachineConfig
	Processes       map[string]*Process
	cancelFunc      map[string]context.CancelFunc
	UpdChanV2       chan struct{}
	MapTest         map[string]map[string]reflect.Type
}

type Process struct {
	OPCClient  *opcua.Client
	ctx        context.Context
	cancelFunc context.CancelFunc
}

func NewProcessManager(ctx context.Context) *ProcessManager {
	tarantoolLeader := tarantool_db_client.GetTarantoolDBClientByKey("tarantool_conn_leader.json")(ctx, true)
	tarantoolApi := tarantool_http_client.GetTarantoolHTTPClient("tarantool_api.json")(ctx)
	return &ProcessManager{
		tarantoolLeader: tarantoolLeader,
		tarantoolApi:    tarantoolApi,
		Mu:              sync.Mutex{},
		CurrentConfigs:  make(map[string]*models.MachineConfig),
		Processes:       make(map[string]*Process),
		cancelFunc:      make(map[string]context.CancelFunc),
		UpdChanV2:       make(chan struct{}, 1),
		MapTest:         map[string]map[string]reflect.Type{},
	}
}

func (pm *ProcessManager) StartProcess(ctx context.Context, machineConfig *models.MachineConfig, varMap map[string]reflect.Type) {
	endpointOPC := machineConfig.ServerURL
	mapEndpoint := machineConfig.ServerURL + machineConfig.MachineName
	machineCfg := machineConfig
	ctx, cancel := context.WithCancel(ctx)
	OPCClient, err := opcClient.SetupOPCUAConnection(endpointOPC)
	if err != nil {
		logrus.Warnf("can't setup connection to OPC UA, err: %v", err)
	}
	process := &Process{
		OPCClient:  OPCClient,
		ctx:        ctx,
		cancelFunc: cancel,
	}
	pm.Mu.Lock()
	pm.Processes[mapEndpoint] = process
	pm.CurrentConfigs[mapEndpoint] = machineCfg
	pm.MapTest[mapEndpoint] = varMap
	pm.Mu.Unlock()
}

func (pm *ProcessManager) ProcessConfiguration(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case _ = <-pm.UpdChanV2:
			for endpoint := range pm.CurrentConfigs {
				go pm.processData(ctx, endpoint)
			}
		}
	}
}

func (pm *ProcessManager) processData(ctx context.Context, endpoint string) {
	ctx, cancel := context.WithCancel(ctx)
	pm.Mu.Lock()
	pm.cancelFunc[endpoint] = cancel
	currCfg, ok := pm.CurrentConfigs[endpoint]
	if !ok {
		logrus.Warnf("can't get config for endpoint: %v", endpoint)
	}
	pm.Mu.Unlock()
	for {
		select {
		case <-ctx.Done():
			return
		default:
			mainNodeID, err := opcClient.GetMainNodeID(pm.Processes[endpoint].OPCClient, *currCfg)
			if err != nil {
				logrus.Warnf("can't get main node ID, err: %v", err)
				continue
			}
			nodes, err := opcClient.BrowseAllNodesFromHandler(pm.Processes[endpoint].OPCClient, mainNodeID)
			if err != nil {
				logrus.Warnf("Error browsing nodes: %v", err)
				continue
			}
			notifyCh, _, subMap, err := opcClient.SubscribeToNodes(ctx, endpoint, pm.Processes[endpoint].OPCClient, pm.MapTest[endpoint], nodes)
			if err != nil {
				// Обработка ошибки подписки на узлы
				logrus.Warnf("Error subscribing to nodes: %v", err)
				continue
			}
			_, _, _ = pm.tarantoolApi.Call("/api/spaces/create_space", struct {
				ServerURL   string `json:"url_server"`
				MachineName string `json:"machine_name"`
				ProcessName string `json:"process_name"`
			}{
				ServerURL:   utils.RemoveColonAndDot(currCfg.ServerURL),
				MachineName: currCfg.MachineName,
				ProcessName: currCfg.ProcessName,
			})
			pm.monitorChanges(endpoint, notifyCh, subMap)
		}
	}
}

func (pm *ProcessManager) monitorChanges(endpoint string, notifyCh <-chan *opcua.PublishNotificationData, subMap map[uint32]string) {
	//timeout := time.After(time.Second * 10)
	//TODO subList []*opcua.Subscription, think over subscription list to cancel if timeout
	logrus.Infof("Start monitoring server: %v, machine: %v, process: %v", pm.CurrentConfigs[endpoint].ServerURL, pm.CurrentConfigs[endpoint].MachineName, pm.CurrentConfigs[endpoint].ProcessName)
	dataMap := make(map[string]interface{})
	subIdMap := make(map[uint32]bool)
	timeForOut := time.Now()
	timeForOutUnix := timeForOut.Unix()
	currCfg := pm.CurrentConfigs[endpoint]
	functionName := "space_" + utils.RemoveColonAndDot(currCfg.ServerURL) + "_" + currCfg.MachineName + "_" + currCfg.ProcessName
	_, _, err := pm.tarantoolApi.Call("/api/spaces/create_space", struct {
		ServerURL   string `json:"url_server"`
		MachineName string `json:"machine_name"`
		ProcessName string `json:"process_name"`
	}{
		ServerURL:   utils.RemoveColonAndDot(currCfg.ServerURL),
		MachineName: currCfg.MachineName,
		ProcessName: currCfg.ProcessName,
	})
	//if err != nil {
	//	logrus.Warnf("unable to make request to tarantool, err: %v", err)
	//}
	for {
		select {
		case res := <-notifyCh:
			if res.Error != nil {
				log.Print(res.Error)
				continue
			}
			switch x := res.Value.(type) {
			case *ua.DataChangeNotification:
				for _, item := range x.MonitoredItems {
					data := item.Value.Value.Value()
					//log.Printf("[%v]Got item to monitor with sub node name %v = %v", endpoint, subMap[res.SubscriptionID], data)
					dataMap[subMap[res.SubscriptionID]] = data
					requestStruct := dynamicStruct(dataMap)

					currentTime := time.Now()
					dateTimeString := currentTime.Format("2006-01-02 15:04:05")
					unixTime := currentTime.Unix()
					requestExtendedStruct := extendDynamicStruct(requestStruct, "dt", dateTimeString, "dt")
					requestExtendedStruct = extendDynamicStruct(requestExtendedStruct, "unix", unixTime, "dt_unix")
					// Выводим теги msgpack для всех полей структуры
					if unixTime-timeForOutUnix == 2 {
						_, err = pm.tarantoolLeader.Call(functionName+"_import_data", []interface{}{requestExtendedStruct})
						if err != nil {
							logrus.Warnf("[%v]error with pavuk, err :%v", functionName+"_import_data", err)
						}
						subIdMap = make(map[uint32]bool)
						timeForOutUnix = unixTime
					}
					if subIdMap[res.SubscriptionID] == true {
						_, err = pm.tarantoolLeader.Call(functionName+"_import_data", []interface{}{requestExtendedStruct})
						if err != nil {
							logrus.Warnf("[%v]error with pavuk, err :%v", functionName+"_import_data", err)
						}
						timeForOutUnix = unixTime
						subIdMap = make(map[uint32]bool)
					}
					subIdMap[res.SubscriptionID] = true
				}
			}
		}
	}
}

func dynamicStruct(dataMap map[string]interface{}) interface{} {
	fields := make([]reflect.StructField, 0, len(dataMap))
	for key, value := range dataMap {
		var fieldType reflect.Type
		switch v := value.(type) {
		case int:
			fieldType = reflect.TypeOf(0)
		case float64:
			fieldType = reflect.TypeOf(float64(0))
		case string:
			fieldType = reflect.TypeOf("")
		case float32:
			fieldType = reflect.TypeOf(float32(0))
		case int64:
			fieldType = reflect.TypeOf(0)
		default:
			fmt.Printf("Unsupported type for key %s: %T\n", key, v)
			continue
		}
		exportedKey := strings.Title(key)
		fields = append(fields, reflect.StructField{
			Name: exportedKey,
			Type: fieldType,
			Tag:  reflect.StructTag(fmt.Sprintf(`json:"%s" msgpack:"%s"`, exportedKey, key)),
		})
	}
	dynamicStructType := reflect.StructOf(fields)

	dynamicStructValue := reflect.New(dynamicStructType).Elem()

	for key, value := range dataMap {
		exportedKey := strings.Title(key)
		field := dynamicStructValue.FieldByName(exportedKey)
		switch v := value.(type) {
		case int:
			field.SetInt(int64(v))
		case float64:
			field.SetFloat(v)
		case string:
			field.SetString(v)
		case float32:
			field.SetFloat(float64(v))
		case int64:
			field.SetInt(int64(v))
		default:
			fmt.Printf("Unsupported type for key %s: %T\n", key, v)
		}
	}

	return dynamicStructValue.Interface()
}

func extendDynamicStruct(dynamicStruct interface{}, newFieldName string, newFieldValue interface{}, msgpackTag string) interface{} {
	dynamicStructValue := reflect.ValueOf(dynamicStruct)
	dynamicStructType := dynamicStructValue.Type()

	newFields := make([]reflect.StructField, dynamicStructType.NumField()+1)
	for i := 0; i < dynamicStructType.NumField(); i++ {
		field := dynamicStructType.Field(i)
		newFields[i] = field
	}

	newFieldType := reflect.TypeOf(newFieldValue)
	newFields[len(newFields)-1] = reflect.StructField{
		Name: strings.Title(newFieldName),
		Type: newFieldType,
		Tag:  reflect.StructTag(fmt.Sprintf(`msgpack:"%s"`, msgpackTag)),
	}

	newStructType := reflect.StructOf(newFields)
	newStructValue := reflect.New(newStructType).Elem()

	for i := 0; i < dynamicStructType.NumField(); i++ {
		field := dynamicStructType.Field(i)
		newStructValue.FieldByName(field.Name).Set(dynamicStructValue.Field(i))
	}

	newStructValue.FieldByName(strings.Title(newFieldName)).Set(reflect.ValueOf(newFieldValue))
	return newStructValue.Interface()
}

func printStructTags(structValue interface{}) {
	structType := reflect.TypeOf(structValue)
	for i := 0; i < structType.NumField(); i++ {
		field := structType.Field(i)
		msgpackTag := field.Tag.Get("msgpack")
		fmt.Printf("Field: %s, msgpack tag: %s, type: %v\n", field.Name, msgpackTag, field.Type)
	}
}
