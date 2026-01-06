package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"users/handlers"
	"users/storage"

	"github.com/gin-gonic/gin"
	"github.com/sashabaranov/go-fastapi"
)

func main() {
	// Определяем путь к файлу данных (работает локально и в Docker)
	dataPath := os.Getenv("DATA_PATH")
	if dataPath == "" {
		dataPath = "users.json" // по умолчанию для локальной разработки
	}

	// Инициализируем storage
	userStorage, err := storage.NewJSONStorage(dataPath)
	if err != nil {
		log.Fatalf("Failed to initialize storage: %v", err)
	}
	handlers.SetUserStorage(userStorage)

	r := gin.Default()

	myRouter := fastapi.NewRouter()

	// Регистрируем user handlers
	myRouter.AddCall("/create", handlers.CreateUserHandler)
	myRouter.AddCall("/list", handlers.GetUsersHandler)

	swagger := myRouter.EmitOpenAPIDefinition()
	swagger.Info.Title = "Users Service"
	swagger.Info.Version = "1.0"
	swagger.BasePath = "/users/api"

	r.GET("/openapi.json", func(c *gin.Context) {
		fmt.Println(swagger)
		c.JSON(http.StatusOK, swagger)
	})

	// Основной обработчик API
	r.POST("/api/*path", myRouter.GinHandler)

	r.Run(":8080")
}
