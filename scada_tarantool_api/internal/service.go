package internal

import "github.com/gin-gonic/gin"

func (p *TarantoolProxy) NewConfig(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	// *
}

func (p *TarantoolProxy) ChangeConfig(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")

}

func (p *TarantoolProxy) DeleteConfig(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")

}

func (p *TarantoolProxy) NewProcess(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
}

func (p *TarantoolProxy) ChangeProcess(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
}

func (p *TarantoolProxy) DeleteProcess(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
}

func (p *TarantoolProxy) NewRole(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
}

func (p *TarantoolProxy) ChangeRole(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
}

func (p *TarantoolProxy) DeleteRole(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")

}

func (p *TarantoolProxy) NewUser(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")

}

func (p *TarantoolProxy) ChangeUser(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")

}

func (p *TarantoolProxy) DeleteUser(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")

}
