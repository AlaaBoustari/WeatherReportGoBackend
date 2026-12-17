package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	router.GET("/health", func(c *gin.Context) {
		c.IndentedJSON(http.StatusOK, gin.H{"status": "ok"})
	})
	issuer, clientID := os.Getenv("COGNITO_ISSUER"), os.Getenv("COGNITO_CLIENT_ID")
	if issuer != "" || clientID != "" {
		if issuer == "" || clientID == "" {
			log.Fatal("set both COGNITO_ISSUER and COGNITO_CLIENT_ID")
		}
		registerProtectedRoutes(router, cognitoVerifier(issuer, clientID))
	}

	if err := router.Run("127.0.0.1:8080"); err != nil {
		log.Fatal(err)
	}
}
