package models

type TestWraper struct {
	Data string `json:"data" msgpack:"data"`
}
type RolesSpace struct {
	RoleName string `json:"role"`
}

type ProcessSpace struct {
	ProcessName        string   `json:"process_name"`
	BrowseNameMainNode string   `json:"browse_name_main_node"`
	BrowseNameSubNode  []string `json:"browse_name_sub_node"`
	NodesNames         []string `json:"nodes_names"`
	ValueUpWarning     []int    `json:"value_up_warning"`
	ValueDownWarning   []int    `json:"value_down_warning"`
	ValueUpAccident    []int    `json:"value_up_accident"`
	ValueDownAccident  []int    `json:"value_down_accident"`
}

type UserSpace struct {
	UserName   string `json:"user_name"`
	UserLog    string `json:"user_log"`
	UserPass   string `json:"user_pass"`
	UserRoleID int    `json:"user_role_id"`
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
