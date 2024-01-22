package transport

import (
	"net/http"
	"io/ioutil"
	"encoding/json"
	"strconv"
	"service/internal/models"

	"github.com/gin-gonic/gin"
)

func (r *router) echo(c *gin.Context) {
	number := c.DefaultQuery("number", "0")
	v, err := strconv.Atoi(number)
	if err != nil {
		c.JSON(http.StatusBadRequest, "where is my mind¿")

		return
	}

	response := r.service.Echo(v)

	c.JSON(http.StatusOK, response)
}

func (r *router) add_opc(c *gin.Context) {
	var opcConf models.OpcConfig

	jsonData, err := ioutil.ReadAll(c.Request.Body)

	if err != nil {

	}
	
	err = json.Unmarshal(jsonData, &opcConf)

	if err != nil {

	}

	response := r.service.Add_opc(&opcConf)

	c.JSON(http.StatusOK, response)
}
