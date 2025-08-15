package controller

import (
	"hmi_plc_borrow_return_backend/entity"
	"hmi_plc_borrow_return_backend/service"
	"hmi_plc_borrow_return_backend/utils"
	"hmi_plc_borrow_return_backend/vo"

	"github.com/gin-gonic/gin"
	"github.com/jinzhu/copier"
)

func FindDeviceInfo(c *gin.Context) {
	var device entity.Device
	var hmiDevice entity.HmiDevice
	var plcDevice entity.PlcDevice
	var hmiService service.HmiService
	var plcService service.PlcService
	var fileService service.FileService
	err := c.BindJSON(&device)
	if err != nil || device.SerialNumber == "" {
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

	hmiDevice.SerialNumber = device.SerialNumber
	hmiResult, err := hmiService.FindDeviceBySerialNumber(hmiDevice)
	if err == nil {
		var resultVO vo.HmiDeviceInfo
		copier.CopyWithOption(&resultVO,&hmiResult, copier.Option{DeepCopy: true})
		if len(hmiResult.CustomFields) != 0 {
			for index, field := range hmiResult.CustomFields {
				if field.Type == 2 {
					fileName, downloadCount, _ := fileService.GetFileNameDownloadCountByUUID(field.Value)
					resultVO.CustomFields[index].FileName = fileName
					resultVO.CustomFields[index].DownloadCount = downloadCount
				}
			}
		}
		device.Type = "1"
		device.Data = resultVO
		res := &utils.Response{Code: 0, Msg: "", Data: device}
		res.Json(c)
		return
	}

	plcDevice.SerialNumber = device.SerialNumber
	plcResult, err := plcService.FindDeviceBySerialNumber(plcDevice)
	if err == nil {
		var resultVO vo.PlcDeviceInfo
		copier.CopyWithOption(&resultVO,&plcResult, copier.Option{DeepCopy: true})
		if len(plcResult.CustomFields) != 0 {
			for index, field := range plcResult.CustomFields {
				if field.Type == 2 {
					fileName, downloadCount, _ := fileService.GetFileNameDownloadCountByUUID(field.Value)
					resultVO.CustomFields[index].FileName = fileName
					resultVO.CustomFields[index].DownloadCount = downloadCount
				}
			}
		}
		device.Type = "2"
		device.Data = resultVO
		res := &utils.Response{Code: 0, Msg: "", Data: device}
		res.Json(c)
		return
	}
	res := &utils.Response{Code: 1, Msg: err.Error()}
	res.Json(c)
}
