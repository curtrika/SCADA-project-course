package models

type GinConfig struct {
	Host string `json:"host"`
	Port string `json:"port"`
}

type TarantoolConfig struct {
	TarantoolURL  string `json:"TarantoolURL"`
	MonitoringURL string `json:"MonitoringURL"`
	Login         string `json:"Login"`
	Password      string `json:"Password"`
}

type TarantoolCfg struct {
	IsLeaderOnly *bool             `json:"IsLeaderOnly"`
	Configs      []TarantoolConfig `json:"Configs"`
}
