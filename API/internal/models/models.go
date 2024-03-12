package models

type Request struct {
	Endpoint string      `json:"endpoint"`
	NodeID   string      `json:"node_id"`
	NewValue interface{} `json:"new_value"`
}

