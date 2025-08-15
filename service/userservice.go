package service

import (
	"crypto/tls"
	"fmt"
	"hmi_plc_borrow_return_backend/cache"
	"hmi_plc_borrow_return_backend/conf"
	. "hmi_plc_borrow_return_backend/db"
	"hmi_plc_borrow_return_backend/entity"
	. "hmi_plc_borrow_return_backend/error"
	"hmi_plc_borrow_return_backend/middleware"
	"hmi_plc_borrow_return_backend/utils"
	"log"
	"strconv"
	"time"

	"github.com/go-ldap/ldap/v3"
)

var (
	logger = log.Default()
)

type UserService struct{}

// func (service *UserService) Login(userName string) (user *entity.User) {
// 	user = new(entity.User)
// 	user.Username = userName
// 	result := user.Login()
// 	return result
// }

func (service *UserService) LdapLogin(user entity.User) (string, error) {
	if err := service.ldapVerify(user.Username, user.Password); err != nil {
		return "", ErrUserLoginFail{Msg: "登入驗證錯誤"}
	} else {
		//檢查user table是否已有該使用者記錄
		if err := Db.Where("username = ?", user.Username).First(&user).Error; err != nil {
			user.LoginTime = time.Now()
			//找不到該使用者資料，新增記錄
			user.CreatedTime = time.Now()
			user.UpdatedTime = time.Now()
			if err := Db.Create(&user).Error; err != nil {
				return "", err
			}
		}
		//找到該使用者，更新登入時間
		user.LoginTime = time.Now()
		if err := Db.Model(user).Select("login_time").Updates(user).Error; err != nil {
			return "", err
		}

		//產生token返回給使用者
		key := strconv.Itoa(time.Now().Nanosecond())
		token := &middleware.TokenData{
			UserId:   user.Id,
			Username: user.Username,
			Password: user.Password,
			Key:      key,
		}
		tokenKey := token.GenerateToken()
		//將token存入緩存
		utils.Cache.Set(tokenKey, token, cache.DefaultExpiration)

		return tokenKey, nil
	}
}

func (service *UserService) ldapVerify(uid, password string) error {
	ldapConfig := conf.Conf.Ldap

	userDN := fmt.Sprintf("uid=%s,%s", uid, ldapConfig.GroupDN)

	l, err := ldap.DialURL(ldapConfig.LdapURL, ldap.DialWithTLSConfig(&tls.Config{
		InsecureSkipVerify: ldapConfig.LdapSkipVerify,
	}))
	if err != nil {
		logger.Printf("error dialing: %s", err.Error())
		return err
	}
	defer l.Close()

	// First bind with a read only user
	err = l.Bind(userDN, password)
	if err != nil {
		logger.Printf("error binding \"%s\": %s", uid, err.Error())
		return err
	}

	return nil
}

func (service *UserService) BarCodeLogin(user entity.User) (string, error) {
	if err := Db.Where("barcode = ?", user.BarCode).First(&user).Error; err != nil {
		return "", ErrUserLoginFail{Msg: "登入驗證錯誤"}
	} else {
		//找到該使用者，更新登入時間
		user.LoginTime = time.Now()
		if err := Db.Model(user).Select("login_time").Updates(user).Error; err != nil {
			return "", err
		}
		//產生token返回給使用者
		key := strconv.Itoa(time.Now().Nanosecond())
		token := &middleware.TokenData{
			UserId:   user.Id,
			Username: user.Username,
			Key:      key,
		}
		tokenKey := token.GenerateToken()
		//將token存入緩存
		utils.Cache.Set(tokenKey, token, cache.DefaultExpiration)

		return tokenKey, nil
	}
}
