package httpx

import "github.com/gin-gonic/gin"

type Response struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func OK(c *gin.Context, data interface{}) {
	c.JSON(200, Response{Code: "ok", Message: "ok", Data: data})
}

func Fail(c *gin.Context, status int, code string, message string) {
	c.JSON(status, Response{Code: code, Message: message})
}
