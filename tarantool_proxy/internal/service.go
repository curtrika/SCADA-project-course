package internal

import (
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"net/http"
	"scada_tarantool_api/internal/models"
)

// ------------------------- Server config space -------------------------

func (p *TarantoolProxy) NewConfig(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.ServerRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
	}
	statusCode, resp, err := p.tarantoolAPI.Call("/api/config/new_config", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, err)
	}
	switch statusCode {
	case 402:
		c.JSON(statusCode, err)
	default:
		c.JSON(statusCode, string(resp))
	}
}

func (p *TarantoolProxy) ChangeConfig(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.NewServerRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
	}
	statusCode, resp, err := p.tarantoolAPI.Call("/api/config/change_config", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, err)
	}
	switch statusCode {
	case 402:
		c.JSON(statusCode, string(resp))
	case 404:
		c.JSON(statusCode, string(resp))
	default:
		c.JSON(statusCode, string(resp))
	}

}

func (p *TarantoolProxy) DeleteConfig(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.DeleteServerRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
	}
	statusCode, resp, err := p.tarantoolAPI.Call("/api/config/delete_config", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, err)
	}
	switch statusCode {
	case 402:
		c.JSON(statusCode, string(resp))
	default:
		c.JSON(statusCode, string(resp))
	}
}

// ------------------------- Process space -------------------------

func (p *TarantoolProxy) NewProcess(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.ProcessRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
	}
	statusCode, resp, err := p.tarantoolAPI.Call("/api/process/new_process", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, err)
	}
	switch statusCode {
	case 402:
		c.JSON(statusCode, string(resp))
	case 404:
		c.JSON(statusCode, string(resp))
	default:
		c.JSON(statusCode, string(resp))
	}
}

func (p *TarantoolProxy) ChangeProcess(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.NewProcessRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
	}
	statusCode, resp, err := p.tarantoolAPI.Call("/api/process/change_process", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, err)
	}
	switch statusCode {
	case 402:
		c.JSON(statusCode, string(resp))
	default:
		c.JSON(statusCode, string(resp))
	}
}

func (p *TarantoolProxy) DeleteProcess(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.DeleteProcessRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
	}
	statusCode, resp, err := p.tarantoolAPI.Call("/api/process/delete_process", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, err)
	}
	switch statusCode {
	case 402:
		c.JSON(statusCode, string(resp))
	default:
		c.JSON(statusCode, string(resp))
	}
}

// ------------------------- Roles space -------------------------

func (p *TarantoolProxy) NewRole(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.RoleRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
	}
	statusCode, resp, err := p.tarantoolAPI.Call("/api/roles/add_role", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, err)
	}
	switch statusCode {
	case 402:
		c.JSON(statusCode, string(resp))
	default:
		c.JSON(statusCode, string(resp))
	}
}

func (p *TarantoolProxy) ChangeRole(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.NewRoleRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
	}
	statusCode, resp, err := p.tarantoolAPI.Call("/api/roles/change_role", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, err)
	}
	switch statusCode {
	case 402:
		c.JSON(statusCode, string(resp))
	default:
		c.JSON(statusCode, string(resp))
	}
}

func (p *TarantoolProxy) DeleteRole(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.DeleteRoleRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
	}
	statusCode, resp, err := p.tarantoolAPI.Call("/api/roles/delete_role", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, err)
	}
	switch statusCode {
	case 402:
		c.JSON(statusCode, string(resp))
	default:
		c.JSON(statusCode, string(resp))
	}

}

// ------------------------- Users space -------------------------

func (p *TarantoolProxy) NewUser(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.UserRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
	}
	statusCode, resp, err := p.tarantoolAPI.Call("/api/users/add_user", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, err)
	}
	switch statusCode {
	case 402:
		c.JSON(statusCode, string(resp))
	default:
		c.JSON(statusCode, string(resp))
	}

}

func (p *TarantoolProxy) ChangeUser(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.NewUserRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
	}
	statusCode, resp, err := p.tarantoolAPI.Call("/api/users/change_user", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, err)
	}
	switch statusCode {
	case 402:
		c.JSON(statusCode, string(resp))
	default:
		c.JSON(statusCode, string(resp))
	}
}

func (p *TarantoolProxy) DeleteUser(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.DeleteUserRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
	}
	statusCode, resp, err := p.tarantoolAPI.Call("/api/users/delete_user", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, err)
	}
	switch statusCode {
	case 402:
		c.JSON(statusCode, string(resp))
	default:
		c.JSON(statusCode, string(resp))
	}
}

// ------------------------- Docs space -------------------------

func (p *TarantoolProxy) NewDoc(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.DocsRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
	}
	statusCode, resp, err := p.tarantoolAPI.Call("/api/docs/add_doc", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, err)
	}
	switch statusCode {
	case 402:
		c.JSON(statusCode, string(resp))
	default:
		c.JSON(statusCode, string(resp))
	}

}

func (p *TarantoolProxy) ChangeDoc(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.NewDocsRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
	}
	statusCode, resp, err := p.tarantoolAPI.Call("/api/docs/change_doc", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, err)
	}
	switch statusCode {
	case 402:
		c.JSON(statusCode, string(resp))
	default:
		c.JSON(statusCode, string(resp))
	}
}

func (p *TarantoolProxy) DeleteDoc(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	var data models.DeleteDocsRequest
	err := c.ShouldBindJSON(&data)
	if err != nil {
		logrus.Warnf("can't unmarshal body, err: %v", err)
	}
	statusCode, resp, err := p.tarantoolAPI.Call("/api/docs/delete_doc", data)
	if err != nil {
		logrus.Warnf("can't make request, err: %v", err)
		c.JSON(http.StatusServiceUnavailable, err)
	}
	switch statusCode {
	case 402:
		c.JSON(statusCode, string(resp))
	default:
		c.JSON(statusCode, string(resp))
	}
}
