package response

import (
	"time"

	"github.com/gin-gonic/gin"
)

type Res struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
	Time string      `json:"time"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(200, Res{
		Code: 200,
		Msg:  "success",
		Data: data,
		Time: time.Now().Format("2006-01-02 15:04:05"),
	})
}

func Error(c *gin.Context, code int, msg string) {
	c.JSON(code, Res{
		Code: code,
		Msg:  msg,
		Data: nil,
		Time: time.Now().Format("2006-01-02 15:04:05"),
	})
}
