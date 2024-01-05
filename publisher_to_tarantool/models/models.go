package models

import (
	"github.com/AlexandrLevkovets/opcua/ua"
)

type NodeDef struct {
	NodeID      *ua.NodeID
	NodeClass   ua.NodeClass
	BrowseName  string
	Description string
	AccessLevel ua.AccessLevelType
	Path        string
	DataType    string
	Writable    bool
	Unit        string
	Scale       string
	Min         string
	Max         string
}

type OpcUaClientFullConfigc struct {
	Endpoint string
	Policy   string //Security policy: None, Basic128Rsa15, Basic256, Basic256Sha256. Default: auto
	Mode     string // Security mode: None, Sign, SignAndEncrypt. Default: auto
	CertFile string // Path to cert.pem. Required for security mode/policy != None
	KeyFile  string // Path to private key.pem. Required for security mode/policy != None
}

type Config struct {
	Endpoint               string   `json:"Endpoint"`
	Policy                 string   `json:"Policy"`
	Mode                   string   `json:"Mode"`
	CertFile               string   `json:"CertFile"`
	KeyFile                string   `json:"KeyFile"`
	NeedNodeDisplayName    string   `json:"NeedNodeDisplayName"`
	NeedSubNodeDisplayName []string `json:"NeedSubNodeDisplayName"`
}
