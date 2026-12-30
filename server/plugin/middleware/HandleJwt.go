package middleware

import (
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"net/http"
	"server/config"
	"server/model/system"
)


func AuthToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		authToken := c.Request.Header.Get("auth-token")
		if authToken == "" {
			system.CustomResult(http.StatusUnauthorized, system.SUCCESS, nil, "Chưa đăng nhập, vui lòng đăng nhập trước", c)
			c.Abort()
			return
		}
		uc, err := system.ParseToken(authToken)
		if uc == nil || (err != nil && !errors.Is(err, jwt.ErrTokenExpired)) {
			system.CustomResult(http.StatusUnauthorized, system.SUCCESS, nil, "Thông tin xác thực không hợp lệ, vui lòng đăng nhập lại", c)
			c.Abort()
			return
		}
		user := system.GetUserById(uc.UserID)
		if user.ID == 0 || user.Status != system.UserEnabled {
			system.CustomResult(http.StatusUnauthorized, system.FAILED, nil, "Tài khoản không khả dụng, vui lòng liên hệ quản trị viên", c)
			c.Abort()
			return
		}
		t := system.GetUserTokenById(uc.UserID)
		if len(t) <= 0 {
			system.CustomResult(http.StatusUnauthorized, system.SUCCESS, nil, "Thông tin xác thực đã hết hiệu lực, vui lòng đăng nhập lại", c)
			c.Abort()
			return
		}
		if t != authToken {
			system.CustomResult(http.StatusUnauthorized, system.SUCCESS, nil, "Tài khoản đã đăng nhập trên thiết bị khác, thông tin xác thực đã hết hiệu lực, vui lòng đăng nhập lại", c)
			c.Abort()
			return
		} else if err != nil && errors.Is(err, jwt.ErrTokenExpired) {
			newToken, _ := system.GenToken(uc.UserID, uc.UserName)
			_ = system.SaveUserToken(newToken, uc.UserID)
			uc, _ = system.ParseToken(newToken)
			c.Header("new-token", newToken)
		}
		c.Set(config.AuthUserClaims, uc)
		c.Next()
	}
}

func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		v, ok := c.Get(config.AuthUserClaims)
		uc, _ := v.(*system.UserClaims)
		if !ok || uc == nil || !isAdmin(uc.UserID) {
			system.CustomResult(http.StatusForbidden, system.FAILED, nil, "Không có quyền quản trị", c)
			c.Abort()
			return
		}
		c.Next()
	}
}

func isAdmin(id uint) bool {
	u := system.GetUserById(id)
	return u.ID != 0 && u.Status == system.UserEnabled && u.Role == system.RoleAdmin
}
