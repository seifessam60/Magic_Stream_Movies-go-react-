package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/seifessam60/MagicStreamMovies/Server/Magic_Stream_Movies_Server/database"
	"github.com/seifessam60/MagicStreamMovies/Server/Magic_Stream_Movies_Server/routes"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func main() {
	router := gin.Default()

	router.GET("/home", func(ctx *gin.Context) {
		ctx.String(200, "Hello World")
	})
	var client *mongo.Client = database.Connect()
	routes.SetupUnprotectedRoutes(router,client)
	routes.SetupProtectedRoutes(router,client)

	if err := router.Run(":8080"); err != nil{
		fmt.Println("Failed to run server", err)
	}

}

