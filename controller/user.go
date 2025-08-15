package controller

import (
	"hmi_plc_borrow_return_backend/entity"
	. "hmi_plc_borrow_return_backend/middleware"
	"hmi_plc_borrow_return_backend/service"
	"hmi_plc_borrow_return_backend/utils"
	"strconv"
	"time"

	"log"

	"github.com/gin-gonic/gin"
)

//登錄
func Login(c *gin.Context) {
	var user entity.User
	var service service.UserService

	err := c.BindJSON(&user)
	if err != nil {
		res := &utils.Response{Code: 1, Msg: "資料格式錯誤"}
		res.Json(c)
		return
	}
	token, err := service.LdapLogin(user)
	if err != nil {
		res := &utils.Response{Code: 1, Msg: err.Error()}
		res.Json(c)
		return
	}

	//計算token過期時間
	expired := strconv.FormatInt(time.Now().Add(24*time.Hour).UnixMilli(), 10)

	res := &utils.Response{Code: 0, Msg: "",
		Data: gin.H{
			"token":   token,
			"expired": expired,
		}}
	res.Json(c)
}

func BarCodeLogin(c *gin.Context) {
	var user entity.User
	var service service.UserService

	err := c.BindJSON(&user)
	if err != nil {
		res := &utils.Response{Code: 1, Msg: "資料格式錯誤"}
		res.Json(c)
		return
	}

	token, err := service.BarCodeLogin(user)
	if err != nil {
		res := &utils.Response{Code: 1, Msg: err.Error()}
		res.Json(c)
		return
	}

	res := &utils.Response{Code: 0, Msg: "",
		Data: gin.H{
			"token": token,
		}}
	res.Json(c)
}

func Check(c *gin.Context) {
	token, exists := c.Get("token")
	if !exists {
		res := &utils.Response{Code: 1, Msg: "尚未登入"}
		res.Json(c)
		return
	} else {
		tokenData := token.(*TokenData)
		res := &utils.Response{Code: 0, Msg: "已登入狀態", Data: tokenData.Username}
		res.Json(c)
		return
	}
}

//登出
func Logout(c *gin.Context) {
	token := c.GetHeader("Authorization")
	log.Println("logout, token: " + token)
	utils.Cache.Delete(token)
	res := &utils.Response{Code: 0, Msg: ""}
	res.Json(c)
}
