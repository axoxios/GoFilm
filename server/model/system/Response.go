package system

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
)


const (
	SUCCESS = 0
	FAILED  = -1
)

type Response struct {
	Code int    `json:"code"`
	Data any    `json:"data"`
	Msg  string `json:"msg"`
}

type PagingData struct {
	List   []any `json:"list"`
	Paging Page  `json:"paging"`
}

type Page struct {
	PageSize  int `json:"pageSize"`
	Current   int `json:"current"`
	PageCount int `json:"pageCount"`
	Total     int `json:"total"`
}

func Result(code int, data any, msg string, c *gin.Context) {
	c.JSON(http.StatusOK, Response{
		Code: code,
		Data: data,
		Msg:  msg,
	})
}

func Success(data any, message string, c *gin.Context) {
	Result(SUCCESS, data, message, c)
}

func SuccessOnlyMsg(message string, c *gin.Context) {
	Result(SUCCESS, nil, message, c)
}

func Failed(message string, c *gin.Context) {
	Result(FAILED, nil, message, c)
}

func FailedWithData(data any, message string, c *gin.Context) {
	Result(FAILED, data, message, c)
}

func CustomResult(statusCode int, code int, data any, msg string, c *gin.Context) {
	c.JSON(statusCode, Response{
		Code: code,
		Data: data,
		Msg:  msg,
	})
}

func ExceptionResult(statusCode int, message string, c *gin.Context) {
	CustomResult(statusCode, SUCCESS, nil, message, c)
}

func GetPage(db *gorm.DB, page *Page) {
	var count int64
	db.Count(&count)
	page.Total = int(count)
	page.PageCount = int((page.Total + page.PageSize - 1) / page.PageSize)
}
