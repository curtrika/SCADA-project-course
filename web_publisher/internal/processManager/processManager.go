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
	mu              sync.Mutex
	CurrentConfigs  map[string]*models.MachineConfig
	processes       map[string]*Process
	cancelFunc      map[string]context.CancelFunc
	UpdChan         chan models.MessageToCommunicate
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
		mu:              sync.Mutex{},
		CurrentConfigs:  make(map[string]*models.MachineConfig),
		processes:       make(map[string]*Process),
		cancelFunc:      make(map[string]context.CancelFunc),
		UpdChan:         make(chan models.MessageToCommunicate, 1),
	}
}

func (pm *ProcessManager) StartProcess(ctx context.Context, machineConfig *models.MachineConfig) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	endpoint := machineConfig.ServerURL
	mapEndpoint := machineConfig.ServerURL + machineConfig.MachineName
	machineCfg := machineConfig
	ctx, cancel := context.WithCancel(ctx)
	OPCClient, err := opcClient.SetupOPCUAConnection(endpoint)
	if err != nil {
		logrus.Warnf("can't setup connection to OPC UA, err: %v", err)
	}
	process := &Process{
		OPCClient:  OPCClient,
		cancelFunc: cancel,
	}
	pm.processes[mapEndpoint] = process
	pm.CurrentConfigs[mapEndpoint] = machineCfg
}

func (pm *ProcessManager) ProcessConfiguration(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case message := <-pm.UpdChan:
			logrus.Infof("Got message %v", message)
			// Запускаем горутину для каждого endpoint
			for endpoint := range pm.CurrentConfigs {
				fmt.Println(pm.CurrentConfigs[endpoint])
				go pm.processData(ctx, endpoint, message.MapAny)
			}
		}
	}
}

func (pm *ProcessManager) processData(ctx context.Context, endpoint string, m map[string]reflect.Type) {
	// Создаем новый контекст и связываем его с каналом отмены
	ctx, cancel := context.WithCancel(ctx)

	// Сохраняем cancel функцию для возможности отмены выполнения горутины
	pm.mu.Lock()
	pm.cancelFunc[endpoint] = cancel
	currCfg, ok := pm.CurrentConfigs[endpoint]
	if !ok {
		logrus.Warnf("can't get data")
	}
	pm.mu.Unlock()
	for {
		// Проверяем ctx.Done() для возможности отмены выполнения
		select {
		case <-ctx.Done():
			return
		default:
			mainNodeID, err := opcClient.GetMainNodeID(pm.processes[endpoint].OPCClient, *currCfg)
			if err != nil {
				logrus.Warnf("can't get main node ID, err: %v", err)
				continue
			}
			// Получение всех внутренних нод по айдишнику главной
			nodes, err := opcClient.BrowseAllNodesFromHandler(pm.processes[endpoint].OPCClient, mainNodeID)
			if err != nil {
				// Обработка ошибки получения узлов
				logrus.Warnf("Error browsing nodes: %v", err)
				continue
			}
			// Подписка на изменения
			notifyCh, subList, subMap, err := opcClient.SubscribeToNodes(ctx, pm.processes[endpoint].OPCClient, m, nodes)
			if err != nil {
				// Обработка ошибки подписки на узлы
				logrus.Warnf("Error subscribing to nodes: %v", err)
				continue
			}
			// Мониторинг изменений
			pm.monitorChanges(endpoint, notifyCh, subMap, subList)
		}
	}
}

/*
	ЧТО НЕОБХОДИМО СДЕЛАТЬ

		После истечения 10 секунд того как в канал перестали поступать даннные (сервер упал/тачка офф),
			то необходимо удалить старый коннект к серверу и попытаться подключиться снова с конфигурацией, которая была
			ВАЖНО: существует метод updateConfig в api_client, который удаляет старый коннект и создает новый
					может быть стоит использовать его
			НО: при использовании метода updateConfig, MonitorChanges считает, что даные перестали поступать и
				спустя 10 секунд заходить в case <-time.After(timeout).
				ТАКОГО БЫТЬ НЕ ДОЛЖНО

*/

func (pm *ProcessManager) monitorChanges(endpoint string, notifyCh <-chan *opcua.PublishNotificationData, subMap map[uint32]string, subList []*opcua.Subscription) {
	//TODO get tarantool client to save data\
	//timeout := time.After(time.Second * 10)
	logrus.Info("Start monitoring")
	dataMap := make(map[string]interface{})
	for {
		select {
		//case <-timeout:
		//	log.Println("TImeout reached")
		//	opcClient.CloseSubscriptions(context.Background(), subList)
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
					currCfg := pm.CurrentConfigs[endpoint]
					fmt.Println(dataMap)
					functionName := "space_" + utils.RemoveColon(currCfg.ServerURL) + "_" + currCfg.MachineName + "_" + currCfg.ProcessName
					var dataTar struct {
						Body string `msgpack:"body"`
					}
					_, _, err := pm.tarantoolApi.Call("/api/spaces/create_space", struct {
						ServerURL   string `json:"url_server"`
						MachineName string `json:"machine_name"`
						ProcessName string `json:"process_name"`
					}{
						ServerURL:   utils.RemoveColon(currCfg.ServerURL),
						MachineName: currCfg.MachineName,
						ProcessName: currCfg.ProcessName,
					})
					//if err != nil {
					//	fmt.Println("unable to call api", err)
					//}
					dynamicStrcut := DynamicStruct(dataMap)

					currentTime := time.Now()
					dateTimeString := currentTime.Format("2006-01-02 15:04:05")
					//fmt.Println("DateTime String:", dateTimeString)
					unixTime := currentTime.Unix()
					extendedStruct := ExtendDynamicStruct(dynamicStrcut, "dt", dateTimeString, "dt")
					extendedStruct = ExtendDynamicStruct(extendedStruct, "unix", unixTime, "dt_unix")
					// Выводим теги msgpack для всех полей структуры
					PrintStructTags(extendedStruct)
					err = pm.tarantoolLeader.CallWithOutput(functionName+"_import_data", []interface{}{extendedStruct}, []interface{}{&dataTar})
					if err != nil {
						logrus.Warnf("[%v]error with pavuk, err :%v", functionName+"_import_data", err)
					}
				}
			}
		}
	}
}

func DynamicStruct(dataMap map[string]interface{}) interface{} {
	fields := make([]reflect.StructField, 0, len(dataMap))
	for key, value := range dataMap {
		var fieldType reflect.Type
		switch v := value.(type) {
		case int:
			fieldType = reflect.TypeOf(int(0))
		case float64:
			fieldType = reflect.TypeOf(float64(0))
		case string:
			fieldType = reflect.TypeOf("")
		case float32:
			fieldType = reflect.TypeOf(float32(0))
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
		default:
			fmt.Printf("Unsupported type for key %s: %T\n", key, v)
		}
	}

	return dynamicStructValue.Interface()
}

// ExtendDynamicStruct добавляет новое поле в структуру, созданную с помощью DynamicStruct.
func ExtendDynamicStruct(dynamicStruct interface{}, newFieldName string, newFieldValue interface{}, msgpackTag string) interface{} {
	dynamicStructValue := reflect.ValueOf(dynamicStruct)
	dynamicStructType := dynamicStructValue.Type()

	// Создаем новую структуру, которая включает в себя все поля из исходной структуры, а также новое поле.
	newFields := make([]reflect.StructField, dynamicStructType.NumField()+1)
	for i := 0; i < dynamicStructType.NumField(); i++ {
		field := dynamicStructType.Field(i)
		newFields[i] = field
	}

	// Добавляем новое поле с указанным тегом msgpack.
	newFieldType := reflect.TypeOf(newFieldValue)
	newFields[len(newFields)-1] = reflect.StructField{
		Name: strings.Title(newFieldName),
		Type: newFieldType,
		Tag:  reflect.StructTag(fmt.Sprintf(`msgpack:"%s"`, msgpackTag)),
	}

	newStructType := reflect.StructOf(newFields)
	newStructValue := reflect.New(newStructType).Elem()

	// Копируем значения из исходной структуры в новую структуру.
	for i := 0; i < dynamicStructType.NumField(); i++ {
		field := dynamicStructType.Field(i)
		newStructValue.FieldByName(field.Name).Set(dynamicStructValue.Field(i))
	}

	// Устанавливаем значение для нового поля.
	newStructValue.FieldByName(strings.Title(newFieldName)).Set(reflect.ValueOf(newFieldValue))

	return newStructValue.Interface()
}

// PrintStructTags выводит имена и теги msgpack для всех полей структуры.
func PrintStructTags(structValue interface{}) {
	structType := reflect.TypeOf(structValue)
	for i := 0; i < structType.NumField(); i++ {
		field := structType.Field(i)
		msgpackTag := field.Tag.Get("msgpack")
		fmt.Printf("Field: %s, msgpack tag: %s\n", field.Name, msgpackTag)
	}
}

func main() {
	// Исходная карта с разными типами значений
	dataMap := map[string]interface{}{
		"vrLevelA": 50,
		"vrLevelB": 86.60254,
		"vrLevelC": "Some string",
		"vrLevelD": float32(123.45),
	}

	// Создаем структуру с помощью DynamicStruct
	dynamicStruct := DynamicStruct(dataMap)

	// Добавляем новое поле в структуру с помощью ExtendDynamicStruct
	extendedStruct := ExtendDynamicStruct(dynamicStruct, "dt", "2023-04-01", "dt")

	// Выводим теги msgpack для всех полей структуры
	PrintStructTags(extendedStruct)
}
