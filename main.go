package main

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	r := setupRouter()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r.Run(":" + port)
}

func setupRouter() *gin.Engine {
	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Hello, World!",
		})
	})

	r.GET("/test", testHandler())
	r.GET("/test/:segment1", testHandler())
	r.GET("/test/:segment1/:segment2", testHandler())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	return r
}

func testHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		segments := []string{"test"}
		if segment1 := c.Param("segment1"); segment1 != "" {
			segments = append(segments, segment1)
		}
		if segment2 := c.Param("segment2"); segment2 != "" {
			segments = append(segments, segment2)
		}

		c.JSON(http.StatusOK, gin.H{
			"message":      "Hello, World from test!",
			"path":         c.Request.URL.Path,
			"pathSegments": segments,
			"queryParams":  c.Request.URL.Query(),
		})
	}
}
