package middleware

import (
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
)

// Cors bật yêu cầu cross-origin
func Cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		origin := c.Request.Header.Get("Origin") // header của yêu cầu
		if origin != "" {
			// nhận origin do client gửi (quan trọng!)
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
			// mọi phương thức yêu cầu cross-origin mà máy chủ hỗ trợ
			c.Header("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE,UPDATE")
			// thiết lập cross-origin cho phép trả về các trường khác, có thể tùy chỉnh trường
			c.Header("Access-Control-Allow-Headers", "Authorization, Content-Length, X-CSRF-Token, Token,session, Content-Type")
			// header mà trình duyệt (client) được phép phân tích (quan trọng)
			c.Header("Access-Control-Expose-Headers", "Content-Length, Access-Control-Allow-Origin, Access-Control-Allow-Headers, Content-Type")
			// đặt thời gian bộ nhớ đệm
			c.Header("Access-Control-Max-Age", "172800")
			// cho phép client gửi thông tin xác thực như cookie (quan trọng)
			c.Header("Access-Control-Allow-Credentials", "true")
		}

		// cho phép kiểm tra loại
		if method == "OPTIONS" {
			c.JSON(http.StatusOK, "ok!")
		}

		defer func() {
			if err := recover(); err != nil {
				log.Printf("Panic info is: %v\n", err)
			}
		}()

		c.Next()
	}
}
