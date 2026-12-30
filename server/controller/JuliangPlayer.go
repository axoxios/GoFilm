package controller

import (
	"io"
	"net/http"
	"server/logic"

	"github.com/gin-gonic/gin"
)

func JuliangPlayer(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	if c.GetHeader("Origin") != "null" {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}
	var body []byte
	action := c.Param("action")
	if c.Request.Method == http.MethodGet {
		action = "preview"
	} else {
		var err error
		body, err = io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10))
		if err != nil {
			c.AbortWithStatus(http.StatusRequestEntityTooLarge)
			return
		}
	}
	status, data := logic.JuliangPlayerJSON(c.Request.Context(), c.Param("site"), action, c.Param("id"), body)
	c.Data(status, "application/json; charset=utf-8", data)
}
