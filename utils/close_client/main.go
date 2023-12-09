package close_client

import (
	"context"
	"fmt"
	"github.com/gopcua/opcua"
)

func CloseClient(client *opcua.Client) error {
	err := client.Close(context.Background())
	if err != nil {
		return fmt.Errorf("ошибка при закрытии клиента: %w", err)
	}
	return nil
}
