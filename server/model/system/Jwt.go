package system

import (
	"errors"
	"log"
	"server/config"
	"server/plugin/common/util"
	"server/plugin/db"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type UserClaims struct {
	UserID   uint   `json:"userID"`
	UserName string `json:"userName"`
	jwt.RegisteredClaims
}

func GenToken(userId uint, userName string) (string, error) {
	uc := UserClaims{
		UserID:   userId,
		UserName: userName,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    config.Issuer,
			Subject:   userName,
			Audience:  jwt.ClaimStrings{"Auth_All"},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(config.AuthTokenExpires * time.Hour)),
			NotBefore: jwt.NewNumericDate(time.Now().Add(-10 * time.Second)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        util.GenerateSalt(),
		},
	}
	priKey, err := util.ParsePriKeyBytes([]byte(config.PrivateKey))
	token, err := jwt.NewWithClaims(jwt.SigningMethodRS256, uc).SignedString(priKey)
	return token, err
}

func ParseToken(tokenStr string) (*UserClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &UserClaims{}, func(token *jwt.Token) (interface{}, error) {
		pub, err := util.ParsePubKeyBytes([]byte(config.PublicKey))
		if err != nil {
			return nil, err
		}
		return pub, nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			claims, _ := token.Claims.(*UserClaims)
			return claims, err
		}
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("token is invalid")
	}
	claims, ok := token.Claims.(*UserClaims)
	if !ok {
		return nil, errors.New("invalid claim type error")
	}
	return claims, err
}


type UserToken struct {
	UserId    uint   `gorm:"primaryKey" json:"userId"`
	Token     string `gorm:"type:text" json:"token"`
	ExpiresAt int64  `json:"expiresAt"`
}

func (ut *UserToken) TableName() string {
	return config.UserTokenTableName
}

func CreateUserTokenTable() {
	if !db.Mdb.Migrator().HasTable(&UserToken{}) {
		if err := db.Mdb.AutoMigrate(&UserToken{}); err != nil {
			log.Println("Create Table UserToken Failed: ", err)
		}
	}
}

func SaveUserToken(token string, userId uint) error {
	ut := UserToken{UserId: userId, Token: token,
		ExpiresAt: time.Now().Add((config.AuthTokenExpires + 7*24) * time.Hour).Unix()}
	return db.Mdb.Save(&ut).Error
}

func GetUserTokenById(userId uint) string {
	var ut UserToken
	if err := db.Mdb.Where("user_id = ?", userId).First(&ut).Error; err != nil {
		return ""
	}
	if ut.ExpiresAt > 0 && ut.ExpiresAt < time.Now().Unix() {
		_ = ClearUserToken(userId)
		return ""
	}
	return ut.Token
}

func ClearUserToken(userId uint) error {
	return db.Mdb.Where("user_id = ?", userId).Delete(&UserToken{}).Error
}
