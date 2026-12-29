package middleware

import (
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"net/http"
	"server/config"
	"server/model/system"
)

/*

 */

// AuthToken chặn kiểm tra token đăng nhập của người dùng
func AuthToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		// lấy token từ header yêu cầu
		authToken := c.Request.Header.Get("auth-token")
		// nếu không có thông tin đăng nhập thì từ chối ngay
		if authToken == "" {
			system.CustomResult(http.StatusUnauthorized, system.SUCCESS, nil, "Chưa đăng nhập, vui lòng đăng nhập trước", c)
			c.Abort()
			return
		}
		// phân tích thông tin trong token
		uc, err := system.ParseToken(authToken)
		// token không phân tích được (sai chữ ký...) bị từ chối ngay (token hết hạn vẫn trả về claims để đổi token mới ở bước sau)
		if uc == nil || (err != nil && !errors.Is(err, jwt.ErrTokenExpired)) {
			system.CustomResult(http.StatusUnauthorized, system.SUCCESS, nil, "Thông tin xác thực không hợp lệ, vui lòng đăng nhập lại", c)
			c.Abort()
			return
		}
		// Mỗi yêu cầu đều đọc trạng thái tài khoản; sau khi bị vô hiệu hóa/xóa, thông tin xác thực cũ không thể gọi bất kỳ API đăng nhập nào.
		user := system.GetUserById(uc.UserID)
		if user.ID == 0 || user.Status != system.UserEnabled {
			system.CustomResult(http.StatusUnauthorized, system.FAILED, nil, "Tài khoản không khả dụng, vui lòng liên hệ quản trị viên", c)
			c.Abort()
			return
		}
		// lấy token hiện còn hiệu lực của người dùng từ bảng user_tokens
		t := system.GetUserTokenById(uc.UserID)
		// bảng không có token nghĩa là đã đăng xuất hoặc phiên đăng nhập đã hết hạn, cần đăng nhập lại
		if len(t) <= 0 {
			system.CustomResult(http.StatusUnauthorized, system.SUCCESS, nil, "Thông tin xác thực đã hết hiệu lực, vui lòng đăng nhập lại", c)
			c.Abort()
			return
		}
		// khi bảng có token, kiểm tra authToken có khớp với bản ghi trong bảng không (đăng nhập một nơi)
		if t != authToken {
			// nếu không khớp, authToken đã hết hiệu lực hoặc đã đăng nhập ở nơi khác, cần đăng nhập lại
			system.CustomResult(http.StatusUnauthorized, system.SUCCESS, nil, "Tài khoản đã đăng nhập trên thiết bị khác, thông tin xác thực đã hết hiệu lực, vui lòng đăng nhập lại", c)
			c.Abort()
			return
		} else if err != nil && errors.Is(err, jwt.ErrTokenExpired) {
			// nếu token đã hết hạn và khớp với bản ghi trong bảng thì cấp token mới
			// tạo token mới
			newToken, _ := system.GenToken(uc.UserID, uc.UserName)
			// ghi token mới trở lại bảng user_tokens
			_ = system.SaveUserToken(newToken, uc.UserID)
			// phân tích UserClaims mới
			uc, _ = system.ParseToken(newToken)
			c.Header("new-token", newToken)
		}
		// lưu UserClaims vào context
		c.Set(config.AuthUserClaims, uc)
		c.Next()
	}
}

// AdminOnly kiểm tra quyền quản trị viên, phải gắn sau AuthToken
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
