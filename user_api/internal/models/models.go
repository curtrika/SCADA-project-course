package models

type ConfigToSend struct {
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
