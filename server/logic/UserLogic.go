package logic

import (
	"errors"
	"regexp"
	"server/model/system"
	"server/plugin/common/util"
	"server/plugin/db"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"
)

type UserLogic struct {
}

var UL *UserLogic

func (ul *UserLogic) UserLogin(account, password string, requireAdmin bool) (token string, info system.UserInfoVo, err error) {
	var u *system.User = system.GetUserByNameOrEmail(account)
	if u == nil || util.PasswordEncrypt(password, u.Salt) != u.Password {
		return "", info, errors.New("Tài khoản hoặc mật khẩu không đúng")
	}
	if u.Status != system.UserEnabled {
		return "", info, errors.New("Tài khoản đã bị vô hiệu hóa, vui lòng liên hệ quản trị viên")
	}
	if requireAdmin && u.Role != system.RoleAdmin {
		return "", info, errors.New("Tài khoản này không có quyền quản trị")
	}
	if token, err = system.GenToken(u.ID, u.UserName); err != nil {
		return "", info, err
	}
	if err = system.SaveUserToken(token, u.ID); err != nil {
		return "", info, err
	}
	return token, toUserInfoVo(u), nil
}

var (
	userNameReg = regexp.MustCompile(`^[\p{L}0-9_]{3,20}$`)
	emailReg    = regexp.MustCompile(`^[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}$`)
)

func (ul *UserLogic) VerifyCaptcha(token, remoteIP string) error {
	c := system.GetSiteBasic()
	if !c.CaptchaEnabled() {
		return nil
	}
	return util.VerifyTurnstile(c.TurnstileSecretKey, token, remoteIP)
}

func (ul *UserLogic) Register(userName, email, password string) (string, system.UserInfoVo, error) {
	var info system.UserInfoVo
	userName = strings.TrimSpace(userName)
	email = strings.TrimSpace(email)
	if !userNameReg.MatchString(userName) {
		return "", info, errors.New("Tên người dùng phải dài 3-20 ký tự, gồm chữ cái (kể cả tiếng Việt có dấu), chữ số hoặc dấu gạch dưới")
	}
	if strings.Contains(userName, "@") {
		return "", info, errors.New("Tên người dùng không được chứa @")
	}
	if email != "" && !emailReg.MatchString(email) {
		return "", info, errors.New("Định dạng email không đúng")
	}
	if n := utf8.RuneCountInString(password); n < 6 || n > 32 {
		return "", info, errors.New("Mật khẩu phải dài từ 6 đến 32 ký tự")
	}
	if system.ExistUserAccount(userName) {
		return "", info, errors.New("Tên người dùng đã được đăng ký")
	}
	if email != "" && system.ExistUserAccount(email) {
		return "", info, errors.New("Email đã được đăng ký")
	}
	u, err := system.CreateMember(userName, email, password)
	if err != nil {
		return "", info, errors.New("Đăng ký thất bại, vui lòng thử lại sau")
	}
	token, err := system.GenToken(u.ID, u.UserName)
	if err != nil {
		return "", info, err
	}
	if err = system.SaveUserToken(token, u.ID); err != nil {
		return "", info, err
	}
	return token, toUserInfoVo(u), nil
}

func toUserInfoVo(u *system.User) system.UserInfoVo {
	return system.UserInfoVo{Id: u.ID, UserName: u.UserName, Email: u.Email, Gender: u.Gender, NickName: u.NickName, Avatar: u.Avatar, Status: u.Status, Role: u.Role, CreatedAt: u.CreatedAt}
}

func (ul *UserLogic) UserLogout() {
	// Xóa token trong bảng user_tokens theo ID người dùng

}

func (ul *UserLogic) ChangePassword(account, password, newPassword string) error {
	var u *system.User = system.GetUserByNameOrEmail(account)
	if u == nil {
		return errors.New("Thông tin người dùng không tồn tại")
	}
	if util.PasswordEncrypt(password, u.Salt) != u.Password {
		return errors.New("Mật khẩu hiện tại không đúng")
	}
	newUser := system.User{}
	newUser.ID = u.ID
	newUser.Password = util.PasswordEncrypt(newPassword, u.Salt)
	system.UpdateUserInfo(newUser)
	return nil
}

func (ul *UserLogic) UpdateProfile(id uint, nickName, email string) (system.UserInfoVo, error) {
	var info system.UserInfoVo
	nickName = strings.TrimSpace(nickName)
	email = strings.TrimSpace(email)
	if utf8.RuneCountInString(nickName) > 20 {
		return info, errors.New("Tên hiển thị không được vượt quá 20 ký tự")
	}
	if email != "" && !emailReg.MatchString(email) {
		return info, errors.New("Định dạng email không đúng")
	}
	err := db.Mdb.Transaction(func(tx *gorm.DB) error {
		var u system.User
		if err := tx.First(&u, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("Người dùng không tồn tại")
			}
			return err
		}
		if email != "" {
			var count int64
			if err := tx.Model(&system.User{}).Where("id <> ? AND (user_name = ? OR email = ?)", id, email, email).
				Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				return errors.New("Email đã được tài khoản khác sử dụng")
			}
		}
		if nickName == "" {
			nickName = u.UserName
		}
		if err := tx.Model(&u).Updates(map[string]any{"nick_name": nickName, "email": email}).Error; err != nil {
			return err
		}
		u.NickName, u.Email = nickName, email
		info = toUserInfoVo(&u)
		return nil
	})
	return info, err
}

func (ul *UserLogic) GetUserInfo(id uint) system.UserInfoVo {
	u := system.GetUserById(id)
	return toUserInfoVo(&u)
}

func (ul *UserLogic) VerifyUserPassword(id uint, password string) bool {
	u := system.GetUserById(id)
	return util.PasswordEncrypt(password, u.Salt) == u.Password
}
