package controllers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/laxman67/MagicStreamMovies/Server/MagicStreamMoviesServer/MagicStreamMoviesServer/database"
	Models "github.com/laxman67/MagicStreamMovies/Server/MagicStreamMoviesServer/MagicStreamMoviesServer/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var movieCollection *mongo.Collection = database.OpenCollection("movies")

func GetMovies() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(
			c.Request.Context(),
			10*time.Second,
		)
		defer cancel()

		var movies []Models.Movie

		cursor, err := movieCollection.Find(ctx, bson.M{})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to fetch movies",
			})
			return
		}
		defer cursor.Close(ctx)

		if err = cursor.All(ctx, &movies); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to decode movies",
			})
			return
		}

		if movies == nil {
			movies = []Models.Movie{}
		}

		c.JSON(http.StatusOK, movies)
	}
}

func GetMovie() gin.HandlerFunc {
	return func(c *gin.Context) {
		// parent := context.Background()
		ctx, cancel := context.WithTimeout(
			c.Request.Context(),
			10*time.Second,
		)
		defer cancel()

		// Get the Imdb_id from Params
		movieId := c.Param("imdb_id")
		if movieId == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Movie ID is Required",
			})
			return
		}

		var movie Models.Movie
		err := movieCollection.FindOne(ctx, bson.M{"imdb_id": movieId}).Decode(&movie)

		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Movie not Found!",
			})
			return

		}

		c.JSON(http.StatusOK, movie)
	}
}

func AddMovie() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(
			c.Request.Context(),
			100*time.Second,
		)
		defer cancel()

		var newMovie Models.Movie

		// 1. Bind JSON body to the Movie struct
		if err := c.ShouldBindJSON(&newMovie); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid request body (JSON binding failed): " + err.Error(),
			})
			return
		}

		// 2. Perform Struct Validation directly using validator/v10
		// if err := validate.Struct(newMovie); err != nil {
		// 	// Extract specific field errors to see exactly what failed
		// 	var errorMessages []string

		// 	// Type-cast the error to validator.ValidationErrors
		// 	if validationErrs, ok := err.(validator.ValidationErrors); ok {
		// 		for _, e := range validationErrs {
		// 			errorMessages = append(errorMessages, e.StructField()+" failed on the '"+e.Tag()+"' tag")
		// 		}
		// 	} else {
		// 		errorMessages = append(errorMessages, err.Error())
		// 	}

		// 	c.JSON(http.StatusBadRequest, gin.H{
		// 		"error":   "Validation failed",
		// 		"details": errorMessages,
		// 	})
		// 	return
		// }

		if err := validate.Struct(newMovie); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Validation failed",
				"details": err.Error(),
			})
			return
		}

		// 3. Save to MongoDB if validation passes
		result, err := movieCollection.InsertOne(ctx, newMovie)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "Failed to add movie",
				"details": err.Error(),
			})
			return
		}

		c.JSON(http.StatusCreated, result)
	}
}
