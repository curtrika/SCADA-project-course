package models

type Request struct {
	Endpoint string      `json:"endpoint"`
	NodeID   string      `json:"node_id"`
	NewValue interface{} `json:"new_value"`
}

// type OpcConfig struct {
// 	Url string `json: "url"`
// 	Browse_name string `json: "url"`
// 	Values_node string `json: "url"`
// 	Name string `json: "url"`
// 	Password string `json: "url"`
// }

// type NodeDef struct {
// 	NodeID      *ua.NodeID
// 	NodeClass   ua.NodeClass
// 	BrowseName  string
// 	Description string
// 	AccessLevel ua.AccessLevelType
// 	Path        string
// 	DataType    string
// 	Writable    bool
// 	Unit        string
// 	Scale       string
// 	Min         string
// 	Max         string
// }

// type OpcUaClientFullConfigc struct {
// 	Endpoint string
// 	Policy   string //Security policy: None, Basic128Rsa15, Basic256, Basic256Sha256. Default: auto
// 	Mode     string // Security mode: None, Sign, SignAndEncrypt. Default: auto
// 	CertFile string // Path to cert.pem. Required for security mode/policy != None
// 	KeyFile  string // Path to private key.pem. Required for security mode/policy != None
// }
