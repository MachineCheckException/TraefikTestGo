package handlers

import (
	"users/models"
	"users/storage"

	"github.com/gin-gonic/gin"
)

var userStorage *storage.JSONStorage

func SetUserStorage(storage *storage.JSONStorage) {
	userStorage = storage
}

func CreateUserHandler(ctx *gin.Context, in models.CreateUserInput) (out models.CreateUserOutput, err error) {
	user := models.User{
		Name:     in.Name,
		Email:    in.Email,
		Password: in.Password,
	}

	createdUser, err := userStorage.CreateUser(user)
	if err != nil {
		return
	}

	createdUser.Password = ""
	out.User = createdUser
	return
}

func GetUsersHandler(ctx *gin.Context, in models.GetUsersInput) (out models.GetUsersOutput, err error) {
	users, err := userStorage.GetUsers()
	if err != nil {
		return
	}

	out.Users = users
	return
}
