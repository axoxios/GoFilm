package controller

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"log"
	"server/config"
	"server/logic"
	"server/model/system"
	"server/plugin/common/util"
)

// Login 管理员登录接口
func Login(c *gin.Context) {
	var u system.User
	if err := c.ShouldBindJSON(&u); err != nil {
		system.Failed("Thông tin đăng nhập không hợp lệ", c)
		return
	}
	if len(u.UserName) <= 0 || len(u.Password) <= 0 {
		system.Failed("Tên người dùng và mật khẩu không được để trống", c)
		return
	}
	token, info, err := logic.UL.UserLogin(u.UserName, u.Password, true)
	if err != nil {
		system.Failed(err.Error(), c)
		return
	}
	c.Header("new-token", token)
	system.Success(info, "Đăng nhập thành công", c)
}

// MemberLogin 前台用户登录(管理员账户同样可以登录前台)
func MemberLogin(c *gin.Context) {
	var u system.User
	if err := c.ShouldBindJSON(&u); err != nil {
		system.Failed("Thông tin đăng nhập không hợp lệ", c)
		return
	}
	if len(u.UserName) <= 0 || len(u.Password) <= 0 {
		system.Failed("Tài khoản và mật khẩu không được để trống", c)
		return
	}
	token, info, err := logic.UL.UserLogin(u.UserName, u.Password, false)
	if err != nil {
		system.Failed(err.Error(), c)
		return
	}
	c.Header("new-token", token)
	system.Success(info, "Đăng nhập thành công", c)
}

// MemberRegister 前台用户注册
func MemberRegister(c *gin.Context) {
	var params struct {
		UserName       string `json:"userName"`
		Email          string `json:"email"`
		Password       string `json:"password"`
		TurnstileToken string `json:"turnstileToken"`
	}
	if err := c.ShouldBindJSON(&params); err != nil {
		system.Failed("Thông tin đăng ký không hợp lệ", c)
		return
	}
	// 后台接入 Cloudflare Turnstile 后, 注册必须先通过人机校验; 未配置时该方法直接放行
	if err := logic.UL.VerifyCaptcha(params.TurnstileToken, c.ClientIP()); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	token, info, err := logic.UL.Register(params.UserName, params.Email, params.Password)
	if err != nil {
		system.Failed(err.Error(), c)
		return
	}
	c.Header("new-token", token)
	system.Success(info, "Đăng ký thành công", c)
}

// Logout 退出登录
func Logout(c *gin.Context) {
	// 获取已登录的用户信息
	v, ok := c.Get(config.AuthUserClaims)
	if !ok {
		system.Failed("Yêu cầu thất bại, không lấy được thông tin đăng nhập", c)
		return
	}
	// 删除 user_tokens 表中对应的 token
	uc, ok := v.(*system.UserClaims)
	if !ok {
		system.Failed("Đăng xuất thất bại, định dạng thông tin định danh không hợp lệ", c)
		return
	}
	err := system.ClearUserToken(uc.UserID)
	if err != nil {
		log.Println("user logOut err: ", err)
	}
	system.SuccessOnlyMsg("Đã đăng xuất", c)
}

// UserPasswordChange 修改用户密码
func UserPasswordChange(c *gin.Context) {
	// 接收密码修改参数
	var params map[string]string
	if err := c.ShouldBindJSON(&params); err != nil {
		system.Failed("Kiểm tra tham số thất bại", c)
		return
	}
	// 校验参数是否存在空值
	if params["password"] == "" || params["newPassword"] == "" {
		system.Failed("Mật khẩu không được để trống", c)
		return
	}
	// 校验新密码是否符合规范
	if err := util.ValidPwd(params["newPassword"]); err != nil {
		system.Failed(fmt.Sprint("Định dạng mật khẩu không hợp lệ: ", err.Error()), c)
		return
	}
	// 获取已登录的用户信息
	v, ok := c.Get(config.AuthUserClaims)
	if !ok {
		system.Failed("Thao tác thất bại, thông tin đăng nhập không hợp lệ", c)
		return
	}
	// 从context中获取用户的登录信息
	uc := v.(*system.UserClaims)
	if err := logic.UL.ChangePassword(uc.UserName, params["password"], params["newPassword"]); err != nil {
		system.Failed(fmt.Sprint("Đổi mật khẩu thất bại: ", err.Error()), c)
		return
	}
	// 密码修改成功后不主动使token失效, 以免影响体验
	system.SuccessOnlyMsg("Đổi mật khẩu thành công", c)
}

// UserProfileUpdate 前台用户修改自己的昵称与邮箱
func UserProfileUpdate(c *gin.Context) {
	// 获取已登录的用户信息
	v, ok := c.Get(config.AuthUserClaims)
	if !ok {
		system.Failed("Thao tác thất bại, thông tin đăng nhập không hợp lệ", c)
		return
	}
	uc, ok := v.(*system.UserClaims)
	if !ok {
		system.Failed("Thao tác thất bại, định dạng thông tin định danh không hợp lệ", c)
		return
	}
	var params struct {
		NickName string `json:"nickName"`
		Email    string `json:"email"`
	}
	if err := c.ShouldBindJSON(&params); err != nil {
		system.Failed("Kiểm tra tham số thất bại", c)
		return
	}
	info, err := logic.UL.UpdateProfile(uc.UserID, params.NickName, params.Email)
	if err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.Success(info, "Đã cập nhật hồ sơ", c)
}

func UserInfo(c *gin.Context) {
	// 从context中获取用户的相关信息
	v, ok := c.Get(config.AuthUserClaims)
	if !ok {
		system.Failed("Lấy thông tin người dùng thất bại, không lấy được thông tin ủy quyền của người dùng", c)
		return
	}
	uc, ok := v.(*system.UserClaims)
	if !ok {
		system.Failed("Lấy thông tin người dùng thất bại, thông tin ủy quyền không hợp lệ", c)
		return
	}
	// 通过用户ID获取用户基本信息
	info := logic.UL.GetUserInfo(uc.UserID)
	system.Success(info, "Lấy thông tin người dùng thành công", c)
}
