package main

import (
	"net/http" // for HTTP status codes

	"github.com/gin-gonic/gin" // import Gin framework
)

func main() {
	r := gin.Default() // like "const app = express()"

	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Hello from Go + Gin 🚀",
		})
	})

	r.GET("/user/:name", func(c *gin.Context) {
		name := c.Param("name") // same as req.params.name
		c.JSON(http.StatusOK, gin.H{"user": name})
	})

	r.Run(":8080")
}
