package controller

import (
	"hmi_plc_borrow_return_backend/service"
	"hmi_plc_borrow_return_backend/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func UploadFile(c *gin.Context) {
	var service service.FileService
	file, err := c.FormFile("file")
	if err != nil {
		res := &utils.Response{Code: 1, Msg: err.Error()}
		res.Json(c)
		return
	}
	_, exists := c.Get("token")
	if !exists {
		res := &utils.Response{Code: 1, Msg: "尚未登入，請進行登入後借用"}
		res.Json(c)
		return
	}
	uuid, err := service.SaveUploadedFile(file)
	if err != nil {
		res := &utils.Response{Code: 1, Msg: err.Error()}
		res.Json(c)
		return
	}
	res := &utils.Response{Code: 0, Msg: "", Data: gin.H{"uuid": uuid, "filename": file.Filename}}
	res.Json(c)
}	

func DownloadFile(c *gin.Context) {
	var service service.FileService
	uuid := c.Param("uuid")
	// _, exists := c.Get("token")
	// if !exists {
	// 	res := &utils.Response{Code: 1, Msg: "尚未登入，請進行登入後借用"}
	// 	res.Json(c)
	// 	return
	// }
	file, err := service.GetFile(uuid)
	if err != nil {
		res := &utils.Response{Code: 1, Msg: err.Error()}
		res.Json(c)
		return
	}

	c.Header("Content-Type", "application/octet-stream")
	c.Header("Content-Disposition", "inline;filename="+file.FileName)
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Cache-Control", "no-cache")
	c.Data(http.StatusOK, "application/octet-stream", file.File)
}