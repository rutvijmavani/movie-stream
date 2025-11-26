package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	fmt.Println("Hello go world!")

	router := gin.Default()

	router.GET("/hello", func(ctx *gin.Context) {
		ctx.String(200, "Hello, Magic Stream Movies")
	})

	err := router.Run(":8080")

	if err != nil {
		fmt.Println("Failed to start server", err)
	}
}
