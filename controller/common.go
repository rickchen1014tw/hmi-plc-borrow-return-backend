package controller

import (
	. "hmi_plc_borrow_return_backend/middleware"
	"hmi_plc_borrow_return_backend/service"
	"hmi_plc_borrow_return_backend/utils"

	"github.com/gin-gonic/gin"
)

//取得4碼隨機數
func GetCheckCode(c *gin.Context) {
	var common service.CommonService

	data, exists := c.Get("token")
	if !exists {
		res := &utils.Response{Code: 1, Msg: "尚未登入，請進行登入後借用"}
		res.Json(c)
		return
	}
	tokenData := data.(*TokenData)
	checkCode := common.GetCheckCode(tokenData.UserId)
	res := &utils.Response{Code: 0, Msg: "", Data: checkCode}
	res.Json(c)
}
