package internal

import (
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"net/http"
	"scada_tarantool_api/internal/models"
)

func errorResponse(err error) gin.H {
	return gin.H{"error": err}
}

// ------------------------- Server config space TESTED -------------------------

// NewConfig TESTED!
func (p *TarantoolProxy) NewConfig(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.ServerRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
		c.JSON(http.StatusBadRequest, errorResponse(err))
	}
	statusCode, _, err := p.tarantoolAPI.Call("/api/config/new_config", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, errorResponse(err))
	}
	switch statusCode {
	case 402:
		c.JSON(http.StatusBadRequest, errorResponse(err))
	case 404:
		c.JSON(http.StatusNotFound, errorResponse(err))
	default:
		c.JSON(http.StatusNoContent, gin.H{"message": "new server config created"})
	}
}

// ChangeConfig TESTED!
func (p *TarantoolProxy) ChangeConfig(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.NewServerRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
		c.JSON(http.StatusBadRequest, errorResponse(err))
	}
	statusCode, _, err := p.tarantoolAPI.Call("/api/config/change_config", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, errorResponse(err))
	}
	switch statusCode {
	case 402:
		c.JSON(http.StatusBadRequest, errorResponse(err))
	case 404:
		c.JSON(http.StatusNotFound, errorResponse(err))
	default:
		c.JSON(http.StatusOK, gin.H{"message": "server config updated successfully"})
	}
}

// DeleteConfig TESTED!
func (p *TarantoolProxy) DeleteConfig(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.DeleteServerRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
		c.JSON(http.StatusBadRequest, errorResponse(err))
	}
	logrus.Infof("got body: %v", data)
	statusCode, _, err := p.tarantoolAPI.Call("/api/config/delete_config", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, errorResponse(err))
	}
	switch statusCode {
	case 402:
		c.JSON(http.StatusBadRequest, errorResponse(err))
	case 404:
		c.JSON(http.StatusNotFound, errorResponse(err))
	default:
		c.JSON(http.StatusOK, gin.H{"message": "server config deleted successfully"})
	}
}

// ------------------------- Process space TESTED-------------------------

// NewProcess TESTED!
func (p *TarantoolProxy) NewProcess(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.ProcessRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
		c.JSON(http.StatusBadRequest, errorResponse(err))
	}
	statusCode, _, err := p.tarantoolAPI.Call("/api/process/new_process", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, errorResponse(err))
	}
	switch statusCode {
	case 402:
		c.JSON(http.StatusBadRequest, errorResponse(err))
	default:
		c.JSON(http.StatusOK, gin.H{"message": "process added successfully"})
	}
}

// ChangeProcess TESTED!
func (p *TarantoolProxy) ChangeProcess(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.NewProcessRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
		c.JSON(http.StatusBadRequest, errorResponse(err))
	}
	statusCode, _, err := p.tarantoolAPI.Call("/api/process/change_process", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, errorResponse(err))
	}
	switch statusCode {
	case 402:
		c.JSON(http.StatusBadRequest, errorResponse(err))
	default:
		c.JSON(http.StatusOK, gin.H{"message": "process changed successfully"})
	}
}

// DeleteProcess TESTED!
func (p *TarantoolProxy) DeleteProcess(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.DeleteProcessRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
		c.JSON(http.StatusBadRequest, errorResponse(err))
	}
	statusCode, resp, err := p.tarantoolAPI.Call("/api/process/delete_process", data)

	// ! Разобраться с обработкой ошибки и передачей ее в ответ
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		logrus.Infof("err: %v, resp: %v", err, string(resp))
		c.JSON(http.StatusOK, gin.H{"error": err.Error()})
	} else {
		switch statusCode {
		case 402:
			c.JSON(http.StatusBadRequest, errorResponse(err))
		default:
			c.JSON(http.StatusOK, gin.H{"message": "process config deleted successfully"})
		}
	}
}

// ------------------------- Roles space -------------------------

func (p *TarantoolProxy) NewRole(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.RoleRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
		c.JSON(http.StatusBadRequest, errorResponse(err))
	}
	statusCode, _, err := p.tarantoolAPI.Call("/api/roles/add_role", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, errorResponse(err))
	}
	switch statusCode {
	case 402:
		c.JSON(http.StatusBadRequest, errorResponse(err))
	default:
		c.JSON(http.StatusOK, gin.H{"message": "New role added"})
	}
}

func (p *TarantoolProxy) ChangeRole(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.NewRoleRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
		c.JSON(http.StatusBadRequest, errorResponse(err))
	}
	statusCode, _, err := p.tarantoolAPI.Call("/api/roles/change_role", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, errorResponse(err))
	}
	switch statusCode {
	case 402:
		c.JSON(http.StatusBadRequest, errorResponse(err))
	default:
		c.JSON(http.StatusOK, gin.H{"message": "Role changes successfully"})
	}
}

func (p *TarantoolProxy) DeleteRole(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.DeleteRoleRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
		c.JSON(http.StatusBadRequest, errorResponse(err))
	}
	statusCode, _, err := p.tarantoolAPI.Call("/api/roles/delete_role", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, errorResponse(err))
	}
	switch statusCode {
	case 402:
		c.JSON(http.StatusBadRequest, errorResponse(err))
	default:
		c.JSON(http.StatusOK, gin.H{"message": "Role deleted successfully"})
	}

}

// ------------------------- Users space -------------------------

func (p *TarantoolProxy) NewUser(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.UserRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
		c.JSON(http.StatusBadRequest, errorResponse(err))
	}
	statusCode, _, err := p.tarantoolAPI.Call("/api/users/add_user", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, errorResponse(err))
	}
	switch statusCode {
	case 402:
		c.JSON(http.StatusBadRequest, errorResponse(err))
	default:
		c.JSON(http.StatusOK, gin.H{"message": "New user added"})
	}

}

func (p *TarantoolProxy) ChangeUser(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.NewUserRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
		c.JSON(http.StatusBadRequest, errorResponse(err))
	}
	statusCode, _, err := p.tarantoolAPI.Call("/api/users/change_user", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, errorResponse(err))
	}
	switch statusCode {
	case 402:
		c.JSON(http.StatusBadRequest, errorResponse(err))
	default:
		c.JSON(http.StatusOK, gin.H{"message": "User changed successfully"})
	}
}

func (p *TarantoolProxy) DeleteUser(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.DeleteUserRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
		c.JSON(http.StatusBadRequest, errorResponse(err))
	}
	statusCode, _, err := p.tarantoolAPI.Call("/api/users/delete_user", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, errorResponse(err))
	}
	switch statusCode {
	case 402:
		c.JSON(http.StatusBadRequest, errorResponse(err))
	default:
		c.JSON(http.StatusOK, gin.H{"message": "User deleted successfully"})
	}
}

// ------------------------- Docs space -------------------------

func (p *TarantoolProxy) NewDoc(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.DocsRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
		c.JSON(http.StatusBadRequest, errorResponse(err))
	}
	statusCode, _, err := p.tarantoolAPI.Call("/api/docs/add_doc", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, errorResponse(err))
	}
	switch statusCode {
	case 402:
		c.JSON(http.StatusBadRequest, errorResponse(err))
	default:
		c.JSON(http.StatusOK, gin.H{"message": "New documentation added"})
	}

}

func (p *TarantoolProxy) ChangeDoc(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.NewDocsRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
		c.JSON(http.StatusBadRequest, errorResponse(err))
	}
	statusCode, _, err := p.tarantoolAPI.Call("/api/docs/change_doc", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, errorResponse(err))
	}
	switch statusCode {
	case 402:
		c.JSON(http.StatusBadRequest, errorResponse(err))
	default:
		c.JSON(http.StatusOK, gin.H{"message": "Documentation updated successfully"})
	}
}

func (p *TarantoolProxy) DeleteDoc(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.DeleteDocsRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
		c.JSON(http.StatusBadRequest, errorResponse(err))
	}
	statusCode, _, err := p.tarantoolAPI.Call("/api/docs/delete_doc", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, errorResponse(err))
	}
	switch statusCode {
	case 402:
		c.JSON(http.StatusBadRequest, errorResponse(err))
	default:
		c.JSON(http.StatusOK, gin.H{"message": "Documentation deleted successfully"})
	}
}
