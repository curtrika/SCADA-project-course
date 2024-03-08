package models

// ------------------------- Server config space -------------------------

type ServerRequest struct {
	ServerURL      string `json:"url_server"`
	MachineName    string `json:"machine_name"`
	LogNameServer  string `json:"log_name_server"`
	PasswordServer string `json:"password_server"`
	ProcessName    string `json:"process_name"`
	BasicMode      string `json:"mode_basic"`
}

type NewServerRequest struct {
	ServerRequest
	OldServerURL   string `json:"url_server_old"`
	OldMachineName string `json:"machine_name_old"`
}

type DeleteServerRequest struct {
	ServerURL   string `json:"url_server"`
	MachineName string `json:"machine_name"`
}

// ------------------------- Process space -------------------------

type ProcessRequest struct {
	ProcessName        string            `json:"process_name"`
	BrowseNameMainNode string            `json:"browse_name_main_node"`
	BrowseNameSubNode  []string          `json:"browse_name_sub_node"`
	NodesNames         map[string]string `json:"nodes_names"`
	ValueUpWarning     map[string]int    `json:"value_up_warning"`
	ValueDownWarning   map[string]int    `json:"value_down_warning"`
	ValueUpAccident    map[string]int    `json:"value_up_accident"`
	ValueDownAccident  map[string]int    `json:"value_down_accident"`
}

type NewProcessRequest struct {
	ProcessRequest
}

type DeleteProcessRequest struct {
	ProcessName string `json:"process_name"`
}

// ------------------------- Roles space  -------------------------

type RoleRequest struct {
	Role string `json:"role"`
}

type NewRoleRequest struct {
	OldRole string `json:"role_old"`
	Role    string `json:"role"`
}

type DeleteRoleRequest struct {
	RoleRequest
}

// ------------------------- Users space  -------------------------

type UserRequest struct {
	UserLogin    string `json:"user_log"`
	UserRoleID   int    `json:"user_role_id"`
	UserPassword string `json:"user_pass"`
	UserName     string `json:"user_name"`
}

type NewUserRequest struct {
	UserRequest
	UserLoginOld string `json:"user_log_old"`
}

type DeleteUserRequest struct {
	UserLogin string `json:"user_log"`
}

// ------------------------- Docs space  -------------------------

type DocsRequest struct {
	S3URl   string `json:"url_on_S3"`
	DocName string `json:"doc_name"`
}

type DeleteDocsRequest struct {
	DocName string `json:"doc_name"`
}

type NewDocsRequest struct {
	DocsRequest
}
