package to_refactor

import (
	"github.com/AlexandrLevkovets/opcua"
	"github.com/AlexandrLevkovets/opcua/ua"
	"log"
	"publisher_to_tarantool/utils"
	"time"
)

type MachineConfig struct {
	// Структура вашей конфигурации для каждого станка
	// ...
}

func subscribeToNodes(machine MachineConfig) {
	// Подписка на изменения нод конкретного станка и обработка данных
	// ...
}

func main() {
	// Имитация загрузки конфигурации из API
	// Эмулируем получение новой конфигурации через некоторое время после старта приложения
	go func() {
		time.Sleep(10 * time.Second) // Предположим, что получаем новую конфигурацию через 10 секунд
		newMachineConfig := MachineConfig{
			// Новая конфигурация
			// ...
		}
		// Обновление конфигурации (можно реализовать через каналы или мьютексы для безопасности)
		updateConfig(newMachineConfig)
	}()

	// Главная горутина, начинающая чтение данных со станков
	for {
		// Получаем текущую конфигурацию
		currentConfig := getCurrentConfig()

		// Запускаем обработку данных для каждого станка из текущей конфигурации
		for _, machine := range currentConfig {
			go subscribeToNodes(machine)
		}

		// Предположим, что читаем данные в течение некоторого времени перед обновлением конфигурации
		time.Sleep(30 * time.Second)

		// Периодическая проверка и обновление конфигурации
		// Можно также реализовать механизм обработки ошибок или повторных попыток обновления конфигурации при неудаче
		// ...
	}
}

func getCurrentConfig() []MachineConfig {
	// Логика получения текущей конфигурации
	// Возвращаем список конфигураций станков
	return []MachineConfig{}
}

func updateConfig(newConfig MachineConfig) {
	// Логика обновления конфигурации
	// ...
}

func processMachine(machine MachineConfig) {
	// Логика чтения данных и отправки их в другой сервис для конкретного станка
	// ...
}

func subscribeToNodes(client *opcua.Client, nodes []models.NodeDef, ctx context.Context) (map[uint32]*ua.NodeID, <-chan *opcua.PublishNotificationData, []*opcua.Subscription, error) {
	// Подписка на изменения нод и получение каналов
	var notifyChArray []<-chan *opcua.PublishNotificationData
	var subscriptionArray []*opcua.Subscription
	var subMap = make(map[uint32]*ua.NodeID)
	for _, value := range nodes {
		// Подписываемся только на нужные ноды
		if utils.Contains(cfg.NeedSubNodeDisplayName, value.BrowseName) {
			subscription, notifyCh, err := utils.SubscribeOnChangesOfNode(client, value.NodeID, false, ctx)
			if err != nil {
				return nil, nil, nil, err
			}
			notifyChArray = append(notifyChArray, notifyCh)
			subscriptionArray = append(subscriptionArray, subscription)
			subMap[subscription.SubscriptionID] = value.NodeID
		}
	}
	notifyCh := utils.MergeWait(notifyChArray...)
	return subMap, notifyCh, subscriptionArray, nil
}

func processDataChanges(subMap map[uint32]*ua.NodeID, notifyCh <-chan *opcua.PublishNotificationData) {
	for {
		select {
		case res := <-notifyCh:
			// Обработка изменений в канале
			if res.Error != nil {
				log.Print(res.Error)
				continue
			}
			switch x := res.Value.(type) {
			case *ua.DataChangeNotification:
				for _, item := range x.MonitoredItems {
					data := item.Value.Value.Value()
					log.Printf("MonitoredItem with client handle,  %v = %v", subMap[res.SubscriptionID], data)
					// Отправка данных в Tarantool
					// ...
					// Запись значений в ноды для управления, если необходимо
					// ...
				}
			default:
				log.Printf("what's this publish result? %T", res.Value)
			}
		}
	}
}
