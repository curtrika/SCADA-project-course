package client

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"log"
	"user_api/internal/models"
)

func ParseConfigHandler(cfgForConn *models.ConfigToSend) func(c *gin.Context) {
	return func(c *gin.Context) {
		if err := c.BindJSON(&cfgForConn); err != nil {
			log.Println("Error parsing JSON:", err)
			c.JSON(400, gin.H{"error": "Invalid JSON"})
			return
		}

		c.JSON(200, gin.H{"message": "Config parsed successfully"})
		fmt.Printf("Parsed Config: %+v\n", cfgForConn)
	}
}

func ChangeValuesOPCHandler() func(c *gin.Context) {
	return func(c *gin.Context) {
		// TODO
	}
}

func DeleteS3FileHandler() func(c *gin.Context) {
	return func(c *gin.Context) {
		// TODO
	}
}

func AddS3FileHandler() func(c *gin.Context) {
	return func(c *gin.Context) {
		// TODO
	}
}
