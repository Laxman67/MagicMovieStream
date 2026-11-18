package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
	Controllers "github.com/laxman67/MagicStreamMovies/Server/MagicStreamMoviesServer/MagicStreamMoviesServer/controllers"
)

func main() {
	// load config

	// cfg := godotenv.Load(".env")

	router := gin.Default()
	router.GET("/hello", func(c *gin.Context) {
		c.String(200, "Hello MagicStream")
	})

	// Movies Request
	router.GET("/movies", Controllers.GetMovies())
	router.GET("/movie/:imdb_id", Controllers.GetMovie())
	router.POST("/movie", Controllers.AddMovie())

	router.POST("/user/register", Controllers.RegisterUser())
	router.POST("/user/login", Controllers.LoginUser())

	if err := router.Run(":8090"); err != nil {
		fmt.Println("Failed to start server..")
	} // listens on 0.0.0.0:8080 by default
}
