package service

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"user_api/internal/client"
	"user_api/internal/models"
)

// SetupGinRouter создает и настраивает маршруты Gin для веб-приложения.
// Этот маршрутизатор предоставляет следующие API-эндпоинты:
//   - POST /parse-config/ .
//   - POST /change-values-OPC .
//   - POST /storage/add-file .
//   - DELETE /storage/delete-file .
func SetupGinRouter(cfgForConn *models.ConfigToSend) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	router.POST("/parse-config", client.ParseConfigHandler(cfgForConn))

	// endpoint for change values in OPC UA server
	router.POST("/change-values-OPC", client.ChangeValuesOPCHandler())

	// endpoint for future S3
	S3Group := router.Group("/storage")
	S3Group.DELETE("/delete-file", client.DeleteS3FileHandler())
	S3Group.POST("/add-file", client.AddS3FileHandler())

	fmt.Println("Gin setup")
	return router
}
