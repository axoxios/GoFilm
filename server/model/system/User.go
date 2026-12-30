package system

import (
	"gorm.io/gorm"
	"log"
	"server/config"
	"server/plugin/common/util"
	"server/plugin/db"
)

type User struct {
	gorm.Model
	UserName string `json:"userName"`
	Password string `json:"password"`
	Salt     string `json:"salt"`
	Email    string `json:"email"`
	Gender   int    `json:"gender"`
	NickName string `json:"nickName"`
	Avatar   string `json:"avatar"`
	Status   int    `json:"status"`
	Role     string `gorm:"size:16;default:member;index" json:"role"`
	Reserve1 string `json:"reserve1"`
	Reserve2 string `json:"reserve2"`
	Reserve3 string `json:"reserve3"`
}

const (
	RoleAdmin  = "admin"
	RoleMember = "member"

	UserEnabled  = 0
	UserDisabled = 1
)

func (u *User) TableName() string {
	return config.UserTableName
}

func CreateUserTable() {
	if err := db.Mdb.AutoMigrate(&User{}); err != nil {
		log.Println("Create Table User Failed: ", err)
	}
}

func ExistUserTable() bool {
	return db.Mdb.Migrator().HasTable(&User{})
}

func InitAdminAccount() {
	user := GetUserByNameOrEmail("admin")
	if user != nil {
		var adminCount int64
		db.Mdb.Model(&User{}).Where("role = ?", RoleAdmin).Count(&adminCount)
		if adminCount == 0 {
			db.Mdb.Model(&User{}).Where("id = ?", user.ID).Update("role", RoleAdmin)
		}
		return
	}
	u := &User{
		UserName: "admin",
		Password: "admin",
		Salt:     util.GenerateSalt(),
		Email:    "administrator@gmail.com",
		Gender:   2,
		NickName: "Zero",
		Avatar:   "empty",
		Status:   0,
		Role:     RoleAdmin,
	}

	u.Password = util.PasswordEncrypt(u.Password, u.Salt)
	db.Mdb.Create(u)
}

func GetUserByNameOrEmail(userName string) *User {
	var u *User
	if err := db.Mdb.Where("user_name = ? OR email = ?", userName, userName).First(&u).Error; err != nil {
		log.Println(err)
		return nil
	}
	return u
}

func GetUserById(id uint) User {
	var user User
	if id == 0 || db.Mdb.First(&user, id).Error != nil {
		return User{}
	}
	return user
}

func UpdateUserInfo(u User) {
	db.Mdb.Model(&u).Updates(User{Password: u.Password, Email: u.Email, NickName: u.NickName, Status: u.Status})
}

func CreateMember(userName, email, password string) (*User, error) {
	u := &User{
		UserName: userName,
		Email:    email,
		NickName: userName,
		Salt:     util.GenerateSalt(),
		Avatar:   "empty",
		Role:     RoleMember,
	}
	u.Password = util.PasswordEncrypt(password, u.Salt)
	if err := db.Mdb.Create(u).Error; err != nil {
		return nil, err
	}
	return u, nil
}

func ExistUserAccount(account string) bool {
	if account == "" {
		return false
	}
	var count int64
	db.Mdb.Model(&User{}).Where("user_name = ? OR email = ?", account, account).Count(&count)
	return count > 0
}
