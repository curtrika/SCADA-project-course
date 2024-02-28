package api_client

//
//import (
//	"fmt"
//	"github.com/gin-gonic/gin"
//	"net/http"
//	"web_publisher/internal/configUpdate"
//	"web_publisher/internal/models"
//)
//
//func HandleUpdateConfig(cfgUpdater *configUpdate.ConfigUpdater) func(c *gin.Context) {
//	return func(c *gin.Context) {
//		c.Writer.Header().Set("Content-Type", "application/json")
//
//		var NewConfig models.Config
//
//		if err := c.ShouldBindJSON(&NewConfig); err != nil {
//			c.JSON(http.StatusBadRequest, errorResponse(err))
//			return
//		}
//		err := cfgUpdater.UpdateConfig(&NewConfig)
//		if err != nil {
//			c.JSON(http.StatusInternalServerError, errorResponse(err))
//		}
//		c.JSON(http.StatusOK, gin.H{"message": "Config updated successfully"})
//	}
//}
//
//func HandlerAddConfig(cfgUpdater *configUpdate.ConfigUpdater) func(c *gin.Context) {
//	return func(c *gin.Context) {
//		c.Writer.Header().Set("Content-Type", "application/json")
//
//		var configToAdd models.Config
//
//		if err := c.ShouldBindJSON(&configToAdd); err != nil {
//			c.JSON(http.StatusBadRequest, errorResponse(err))
//			return
//		}
//		cfgUpdater.AddConfig(&configToAdd)
//		c.JSON(http.StatusOK, gin.H{"message": "New config added successfully"})
//	}
//}
//
//func HandlerDeleteConfig(cfgUpdater *configUpdate.ConfigUpdater) func(c *gin.Context) {
//	return func(c *gin.Context) {
//		c.Writer.Header().Set("Content-Type", "application/json")
//
//		var data struct {
//			Endpoint string `json:"Endpoint"`
//		}
//		if err := c.ShouldBindJSON(&data); err != nil {
//			c.JSON(http.StatusBadRequest, errorResponse(err))
//			return
//		}
//		fmt.Println(data.Endpoint)
//		cfgUpdater.DeleteConfig(data.Endpoint)
//		c.JSON(http.StatusOK, gin.H{"message": "Config deleted successfully"})
//	}
//}
//
//func HandlerGetConfig(cfgUpdater *configUpdate.ConfigUpdater) func(c *gin.Context) {
//	return func(c *gin.Context) {
//		c.Writer.Header().Set("Content-Type", "application/json")
//
//		var data struct {
//			Endpoint string `json:"Endpoint"`
//		}
//		if err := c.ShouldBindJSON(&data); err != nil {
//			c.JSON(http.StatusBadRequest, errorResponse(err))
//		}
//		cfgForEndpoint, err := cfgUpdater.GetConfig(data.Endpoint)
//		if err != nil {
//			// return nothing
//			c.JSON(http.StatusInternalServerError, errorResponse(err))
//			return
//		}
//		c.JSON(http.StatusOK, cfgForEndpoint)
//	}
//}
//
//func HandlerGetAllConfigs(cfgUpdater *configUpdate.ConfigUpdater) func(c *gin.Context) {
//	return func(c *gin.Context) {
//		c.Writer.Header().Set("Content-Type", "application/json")
//
//		cfgs := cfgUpdater.GetAllConfigs()
//
//		c.JSON(http.StatusOK, cfgs)
//	}
//}
