package models

import "reflect"

type Config struct {
	Endpoint               string   `json:"Endpoint"`
	Policy                 string   `json:"Policy"`
	Mode                   string   `json:"Mode"`
	CertFile               string   `json:"CertFile"`
	KeyFile                string   `json:"KeyFile"`
	NeedNodeDisplayName    string   `json:"NeedNodeDisplayName"`
	NeedSubNodeDisplayName []string `json:"NeedSubNodeDisplayName"`
}

type GinConfig struct {
	Host string `json:"host"`
	Port string `json:"port"`
}

type ServerConfig struct {
	ServerURL      string `json:"url_server"`
	ProcessName    string `json:"process_name"`
	MachineName    string `json:"machine_name"`
	ServerLogName  string `json:"log_name_server"`
	ServerPassword string `json:"password_server"`
	BasicMode      bool   `json:"mode_basic"`
}

type ProcessConfig struct {
	BrowseNameMainNode string            `json:"browse_name_main_node"`
	NodesNames         map[string]string `json:"nodes_names"`
	BrowseNameSubNode  map[string]string `json:"browse_name_sub_node"`
}

type MachineConfig struct {
	ServerConfig
	ProcessConfig
}

type MessageToCommunicate struct {
	MachineConfig
	MapAny map[string]reflect.Type
}
