package main

import (
	"net/http"

	"echo/handlers"

	"github.com/gin-gonic/gin"
	"github.com/sashabaranov/go-fastapi"
)

func main() {
	r := gin.Default()

	myRouter := fastapi.NewRouter()

	myRouter.AddCall("/echo", handlers.EchoHandler)

	swagger := myRouter.EmitOpenAPIDefinition()
	swagger.Info.Title = "Echo Service"
	swagger.Info.Version = "1.0"
	swagger.BasePath = "/echo/api"

	r.GET("/openapi.json", func(c *gin.Context) {
		c.JSON(http.StatusOK, swagger)
	})

	r.POST("/api/*path", myRouter.GinHandler)

	r.Run(":8080")
}
