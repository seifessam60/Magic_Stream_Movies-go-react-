package routes

import (
	"github.com/gin-gonic/gin"
	controller "github.com/seifessam60/MagicStreamMovies/Server/Magic_Stream_Movies_Server/controllers"
	"github.com/seifessam60/MagicStreamMovies/Server/Magic_Stream_Movies_Server/middleware"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func SetupProtectedRoutes(router *gin.Engine, client *mongo.Client){
	router.Use(middleware.AuthMiddleware())
	router.GET("/movie/:movie_id", controller.GetMovie(client))
	router.POST("/addmovie", controller.AddMovie(client))
	router.GET("/recommendedmovies",controller.GetRecommendedMovies(client))
	router.PATCH("/updatereview/:imdb_id",controller.AdminReviewUpdate(client))
}