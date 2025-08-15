package main

import (
	"context"
	"hmi_plc_borrow_return_backend/conf"
	"hmi_plc_borrow_return_backend/router"
	"hmi_plc_borrow_return_backend/utils"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {

	// defer db.Db.Close()

	//加载日志
	log := utils.Log()

	gin.SetMode(conf.Conf.Server.Model)

	router := router.InitRouter()

	srv := &http.Server{
		Addr:    conf.Conf.Server.Address,
		Handler: router,
	}
	
	go func() {
		//啟動服務
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("listen: %s \n", err)
		}
		log.Debug("listen: %s \n", conf.Conf.Server.Address)
	}()

	quit := make(chan os.Signal)
	//監聽消息
	signal.Notify(quit, os.Interrupt)
	<-quit
	log.Println("Shutdown Server ...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server Shutdown:", err)
	}
	log.Println("Server exiting")

}
