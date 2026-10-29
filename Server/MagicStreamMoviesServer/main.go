package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {

	router := gin.Default()
	router.GET("/hello", func(c *gin.Context) {
		c.String(200, "Hello MagicStream")
	})

	if err := router.Run(":8090"); err != nil {
		fmt.Println("Failed to start server..")
	} // listens on 0.0.0.0:8080 by default
}
