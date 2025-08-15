package controller

import (
	"hmi_plc_borrow_return_backend/entity"
	"hmi_plc_borrow_return_backend/service"
	"hmi_plc_borrow_return_backend/utils"

	"github.com/gin-gonic/gin"
)

//查詢設備事件歷史
func FindHmiEventList(c *gin.Context) {
	var event entity.Event
	var service service.EventService
	err := c.BindJSON(&event)
	if err != nil {
		res := &utils.Response{Code: 1, Msg: "資料格式錯誤"}
		res.Json(c)
		return
	}
	_, exists := c.Get("token")
	if !exists {
		res := &utils.Response{Code: 1, Msg: "尚未登入，請進行登入後借用"}
		res.Json(c)
		return
	}
	result, err := service.FindEventList(event)
	if err != nil {
		res := &utils.Response{Code: 1, Msg: err.Error()}
		res.Json(c)
		return
	}
	res := &utils.Response{Code: 0, Msg: "", Data: result}
	res.Json(c)
}
