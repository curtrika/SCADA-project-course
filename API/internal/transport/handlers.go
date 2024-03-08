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

func (r *router) change_value(c *gin.Context) {
	var request models.Request

	jsonData, err := ioutil.ReadAll(c.Request.Body)

	if err != nil {

	}
	
	err = json.Unmarshal(jsonData, &request)

	if err != nil {

	}

	response := r.service.Change_value(&request)

	c.JSON(http.StatusOK, response)
}
