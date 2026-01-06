package models

type User struct {
	ID       int    `json:"id"`
	Name     string `json:"name" binding:"required,min=5,max=10"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password,omitempty"`
}

type CreateUserInput struct {
	Name     string `json:"name" binding:"required,min=5,max=10"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password"`
}

type GetUsersInput struct {
	// Пустая структура для получения списка пользователей
}

type GetUsersOutput struct {
	Users []User `json:"users"`
}

type CreateUserOutput struct {
	User User `json:"user"`
}
