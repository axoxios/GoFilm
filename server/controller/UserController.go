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

func Logout(c *gin.Context) {
	v, ok := c.Get(config.AuthUserClaims)
	if !ok {
		system.Failed("Yêu cầu thất bại, không lấy được thông tin đăng nhập", c)
		return
	}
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

func UserPasswordChange(c *gin.Context) {
	var params map[string]string
	if err := c.ShouldBindJSON(&params); err != nil {
		system.Failed("Kiểm tra tham số thất bại", c)
		return
	}
	if params["password"] == "" || params["newPassword"] == "" {
		system.Failed("Mật khẩu không được để trống", c)
		return
	}
	if err := util.ValidPwd(params["newPassword"]); err != nil {
		system.Failed(fmt.Sprint("Định dạng mật khẩu không hợp lệ: ", err.Error()), c)
		return
	}
	v, ok := c.Get(config.AuthUserClaims)
	if !ok {
		system.Failed("Thao tác thất bại, thông tin đăng nhập không hợp lệ", c)
		return
	}
	uc := v.(*system.UserClaims)
	if err := logic.UL.ChangePassword(uc.UserName, params["password"], params["newPassword"]); err != nil {
		system.Failed(fmt.Sprint("Đổi mật khẩu thất bại: ", err.Error()), c)
		return
	}
	system.SuccessOnlyMsg("Đổi mật khẩu thành công", c)
}

func UserProfileUpdate(c *gin.Context) {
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
	info := logic.UL.GetUserInfo(uc.UserID)
	system.Success(info, "Lấy thông tin người dùng thành công", c)
}
