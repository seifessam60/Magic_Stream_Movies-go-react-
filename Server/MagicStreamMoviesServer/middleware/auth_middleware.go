package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/seifessam60/MagicStreamMovies/Server/Magic_Stream_Movies_Server/utils"
)

func AuthMiddleware() gin.HandlerFunc{
	return func(c *gin.Context) {
		token, err := utils.GetAccessToken(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":err.Error(),
			})
			c.Abort()
			return 
		}
		if token == ""{
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "No Token Provided",
			})
			c.Abort()
			return 
		}
		claims, err := utils.ValidateToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":"Invalid Token",
			})
			c.Abort()
			return 
		}
		c.Set("userId",claims.UserId)
		c.Set("role",claims.Role)
		c.Next()
	}
}