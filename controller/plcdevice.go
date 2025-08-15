package controller

import (
	"hmi_plc_borrow_return_backend/entity"
	. "hmi_plc_borrow_return_backend/middleware"
	"hmi_plc_borrow_return_backend/service"
	"hmi_plc_borrow_return_backend/utils"
	"hmi_plc_borrow_return_backend/vo"

	"github.com/jinzhu/copier"

	"github.com/gin-gonic/gin"
)

//查詢PLC設備清單
func FindPlcDeviceList(c *gin.Context) {
	var sevice service.PlcService
	var fileService service.FileService
	result, err := sevice.FindDeviceList()
	if err != nil {
		res := &utils.Response{Code: 1, Msg: err.Error()}
		res.Json(c)
		return
	}
	
	deviceList := make([]vo.PlcDeviceInfo, len(result))

	copier.CopyWithOption(&deviceList,&result, copier.Option{DeepCopy: true})
	for _, device := range deviceList {
		if len(device.CustomFields) != 0 {
			for index, field := range device.CustomFields {
				if field.Type == 2 {
					fileName, downloadCount, _ := fileService.GetFileNameDownloadCountByUUID(field.Value)
					device.CustomFields[index].FileName = fileName
					device.CustomFields[index].DownloadCount = downloadCount
				}
			}
		}
	}

	res := &utils.Response{Code: 0, Msg: "", Data: deviceList}
	res.Json(c)
}

//查詢PLC設備
func FindPlcDevice(c *gin.Context) {
	var device entity.PlcDevice
	var service service.PlcService
	err := c.BindJSON(&device)
	if err != nil || device.Id == 0 {
		res := &utils.Response{Code: 1, Msg: "資料格式錯誤"}
		res.Json(c)
		return
	}
	_, exists := c.Get("token")
	if !exists {
		res := &utils.Response{Code: 1, Msg: "尚未登入，請進行登入後再查詢"}
		res.Json(c)
		return
	}
	result, err := service.FindDevice(device)
	if err != nil {
		res := &utils.Response{Code: 1, Msg: err.Error()}
		res.Json(c)
		return
	}
	res := &utils.Response{Code: 0, Msg: "", Data: result}
	res.Json(c)
}

//新增PLC設備
func AddPlcDevice(c *gin.Context) {
	var device entity.PlcDevice
	var service service.PlcService
	err := c.BindJSON(&device)
	//err := c.ShouldBind(&device)
	if err != nil {
		res := &utils.Response{Code: 1, Msg: "資料格式錯誤"}
		res.Json(c)
		return
	}
	if(device.SerialNumber == "" || device.Brand == "" ||device.ModelName == "") {
		res := &utils.Response{Code: 1, Msg: "序號/品牌/型號為必填欄位"}
		res.Json(c)
		return
	}
	if(len(device.CustomFields) != 0) {
		for _,device := range device.CustomFields {
			if(device.Key == "" || device.Value == "") {
				res := &utils.Response{Code: 1, Msg: "自訂欄位KEY/VALUE為必填欄位"}
				res.Json(c)
				return
			}
		}
	}
	
	data, exists := c.Get("token")
	if !exists {
		res := &utils.Response{Code: 1, Msg: "尚未登入，請進行登入後借用"}
		res.Json(c)
		return
	}
	tokenData := data.(*TokenData)
	if err := service.AddDevice(device, tokenData.UserId); err != nil {
		res := &utils.Response{Code: 1, Msg: "新增失敗"}
		res.Json(c)
		return
	} else {
		res := &utils.Response{Code: 0, Msg: "新增成功"}
		res.Json(c)
		return
	}
}

//更新PLC設備
func UpdatePlcDevice(c *gin.Context) {
	var device entity.PlcDevice
	var service service.PlcService
	err := c.BindJSON(&device)
	if err != nil {
		res := &utils.Response{Code: 1, Msg: "資料格式錯誤"}
		res.Json(c)
		return
	}
	if(device.SerialNumber == "" || device.Brand == "" ||device.ModelName == "") {
		res := &utils.Response{Code: 1, Msg: "序號/品牌/型號為必填欄位"}
		res.Json(c)
		return
	}
	if(len(device.CustomFields) != 0) {
		for _,device := range device.CustomFields {
			if(device.Key == "" || device.Value == "") {
				res := &utils.Response{Code: 1, Msg: "自訂欄位KEY/VALUE為必填欄位"}
				res.Json(c)
				return
			}
		}
	}

	data, exists := c.Get("token")
	if !exists {
		res := &utils.Response{Code: 1, Msg: "尚未登入，請進行登入後借用"}
		res.Json(c)
		return
	}
	tokenData := data.(*TokenData)
	if err := service.UpdateDevice(device, tokenData.UserId); err != nil {
		res := &utils.Response{Code: 1, Msg: "更新失敗"}
		res.Json(c)
		return
	} else {
		res := &utils.Response{Code: 0, Msg: "更新成功"}
		res.Json(c)
		return
	}
}

//移除PLC設備
func DeletePlcRevice(c *gin.Context) {
	var device entity.PlcDevice
	var service service.PlcService
	err := c.BindJSON(&device)
	if err != nil {
		res := &utils.Response{Code: 1, Msg: "資料格式錯誤"}
		res.Json(c)
		return
	}
	data, exists := c.Get("token")
	if !exists {
		res := &utils.Response{Code: 1, Msg: "尚未登入，請進行登入後借用"}
		res.Json(c)
		return
	}
	tokenData := data.(*TokenData)
	if err := service.DeleteDevice(device, tokenData.UserId); err != nil {
		res := &utils.Response{Code: 1, Msg: err.Error()}
		res.Json(c)
		return
	} else {
		res := &utils.Response{Code: 0, Msg: "刪除成功"}
		res.Json(c)
		return
	}
}

//借用PLC設備
func BorrowPlcDevice(c *gin.Context) {
	var device entity.PlcDevice
	var service service.PlcService
	err := c.BindJSON(&device)
	if err != nil {
		res := &utils.Response{Code: 1, Msg: "資料格式錯誤"}
		res.Json(c)
		return
	}
	if device.Id == 0 {
		res := &utils.Response{Code: 1, Msg: "請求缺少設備訊息"}
		res.Json(c)
		return
	}
	data, exists := c.Get("token")
	if !exists {
		res := &utils.Response{Code: 1, Msg: "尚未登入，請進行登入後借用"}
		res.Json(c)
		return
	}
	tokenData := data.(*TokenData)
	if err := service.BorrowDevice(device, tokenData.UserId); err != nil {
		res := &utils.Response{Code: 1, Msg: err.Error()}
		res.Json(c)
		return
	} else {
		res := &utils.Response{Code: 0, Msg: "借出成功"}
		res.Json(c)
		return
	}
}

//歸還PLC設備
func ReturnPlcDevice(c *gin.Context) {
	var device entity.PlcDevice
	var service service.PlcService
	err := c.BindJSON(&device)
	if err != nil {
		res := &utils.Response{Code: 1, Msg: "資料格式錯誤"}
		res.Json(c)
		return
	}
	if device.Id == 0 {
		res := &utils.Response{Code: 1, Msg: "請求缺少設備訊息"}
		res.Json(c)
		return
	}
	data, exists := c.Get("token")
	if !exists {
		res := &utils.Response{Code: 1, Msg: "尚未登入，請進行登入後借用"}
		res.Json(c)
		return
	}
	tokenData := data.(*TokenData)
	if err := service.ReturnDevice(device, tokenData.UserId); err != nil {
		res := &utils.Response{Code: 1, Msg: err.Error()}
		res.Json(c)
		return
	} else {
		res := &utils.Response{Code: 0, Msg: "歸還成功"}
		res.Json(c)
		return
	}
}

//查詢用戶已借用PLC設備
func FindPlcBorrowedList(c *gin.Context) {
	var sevice service.PlcService
	data, exists := c.Get("token")
	if !exists {
		res := &utils.Response{Code: 1, Msg: "尚未登入，請進行登入後查詢"}
		res.Json(c)
		return
	}
	tokenData := data.(*TokenData)
	result, err := sevice.FindBorrowedList(tokenData.UserId)
	if err != nil {
		res := &utils.Response{Code: 1, Msg: err.Error()}
		res.Json(c)
		return
	}
	res := &utils.Response{Code: 0, Msg: "", Data: result}
	res.Json(c)
}
