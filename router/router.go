package router

import (
	"hmi_plc_borrow_return_backend/controller"
	"hmi_plc_borrow_return_backend/middleware"
	"io/ioutil"
	"strings"

	"github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"
)

func InitRouter() *gin.Engine {

	router := gin.New()

	//當機時可以恢復
	router.Use(gin.Recovery())

	router.Static("/static", "static")

	//跨域middleware
	router.Use(middleware.Cors())

	//日誌middleware
	router.Use(middleware.Logger())

	register(router)

	router.Use(static.Serve("/", static.LocalFile("dist", true)))
	router.NoRoute(func(c *gin.Context) {
		accept := c.Request.Header.Get("Accept")
		flag := strings.Contains(accept, "text/html")
		if flag {
			content, err := ioutil.ReadFile("dist/index.html")
			if (err) != nil {
				c.Writer.WriteHeader(404)
				c.Writer.WriteString("Not Found")
				return
			}
			c.Writer.WriteHeader(200)
			c.Writer.Header().Add("Accept", "text/html")
			c.Writer.Write((content))
			c.Writer.Flush()
		}
	})

	return router

}

func register(router *gin.Engine) {

	//登入
	router.POST("/api/login", controller.Login)
	//BarCode登入
	router.POST("/api/barcodelogin", controller.BarCodeLogin)
	//登出
	router.POST("/api/logout", controller.Logout)

	router.GET("/api/publickey", controller.GetPublicKey)

	router.GET("/api/dashboardinfo/:hardwarekey/:ciphertext", controller.GetDashboardInfo)

	jwtUser := router.Group("/api/user", middleware.Jwt())
	{
		//檢查是否已登入
		jwtUser.POST("/check", controller.Check)
	}

	jwtDevice := router.Group("/api/device", middleware.Jwt())
	{
		//查尋設備資訊
		jwtDevice.POST("/query", controller.FindDeviceInfo)

		//查尋HMI設備清單
		jwtDevice.POST("/hmi/list", controller.FindHmiDeviceList)
		//查詢HMI設備
		jwtDevice.POST("/hmi/query", controller.FindHmiDevice)
		//查尋用戶已借用HMI設備
		jwtDevice.POST("/hmi/borrowedlist", controller.FindHmiBorrowedList)
		//新增HMI設備
		jwtDevice.POST("/hmi/add", controller.AddHmiDevice)
		//更新HMI設備
		jwtDevice.POST("/hmi/update", controller.UpdateHmiDevice)
		//移除HMI設備
		jwtDevice.POST("/hmi/delete", controller.DeleteHmiRevice)
		//借用HMI設備
		jwtDevice.POST("/hmi/borrow", controller.BorrowHmiDevice)
		//歸還設備
		jwtDevice.POST("/hmi/return", controller.ReturnHmiDevice)

		//查設PLC設備清單
		jwtDevice.POST("/plc/list", controller.FindPlcDeviceList)
		//查詢HMI設備
		jwtDevice.POST("/plc/query", controller.FindPlcDevice)
		//查尋用戶已借用PLC設備
		jwtDevice.POST("/plc/borrowedlist", controller.FindPlcBorrowedList)
		//新增PLC設備
		jwtDevice.POST("/plc/add", controller.AddPlcDevice)
		//更新PLC設備
		jwtDevice.POST("/plc/update", controller.UpdatePlcDevice)
		//移除HMI設備
		jwtDevice.POST("/plc/delete", controller.DeletePlcRevice)
		//借用HMI設備
		jwtDevice.POST("/plc/borrow", controller.BorrowPlcDevice)
		//歸還設備
		jwtDevice.POST("/plc/return", controller.ReturnPlcDevice)

		//查詢設備事件歷史
		jwtDevice.POST("/eventlist", controller.FindHmiEventList)
	}
	jwtFile := router.Group("/api/file", middleware.Jwt())
	{	
		//檔案上傳
		jwtFile.POST("/upload", controller.UploadFile)
		//檔案下載
		// jwtFile.GET("/download/:uuid", controller.DownloadFile)
	}
	//檔案下載
	router.GET("/api/file/download/:uuid", controller.DownloadFile)
	jwtCommon := router.Group("/api/common", middleware.Jwt())
	{
		//獲取驗證碼
		jwtCommon.GET("/checkcode", controller.GetCheckCode)
	}

}
