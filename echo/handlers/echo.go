package handlers

import (
	"echo/models"

	"github.com/gin-gonic/gin"
)

func EchoHandler(ctx *gin.Context, in models.EchoInput) (out models.EchoOutput, err error) {
	out.OriginalInput = in
	return
}

