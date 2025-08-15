package controller

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"hmi_plc_borrow_return_backend/entity"
	"hmi_plc_borrow_return_backend/utils"
	"log"

	"github.com/gin-gonic/gin"
)

type DeviceInfoResponse struct {
	DomainName string `json:"domain_name"`
	EasyAccess bool   `json:"easyaccess"`
	Dashboard  bool   `json:"dashboard"`
	PayPeriod  string `json:"pay_period"`
}

var order = 0

var deviceInfoResponseArray = [4]DeviceInfoResponse{
	{
		"",
		false,
		false,
		"0",
	},
	{
		"Rick_Test",
		true,
		false,
		"0",
	},
	{
		"",
		true,
		true,
		"180",
	},
	{
		"TestDomain",
		true,
		true,
		"250",
	},
}

func GetPublicKey(c *gin.Context) {
	var rsa entity.RSA
	publicKey := rsa.FindPublicKey()
	res := &utils.Response{Code: 0, Msg: "", Data: publicKey}
	res.Json(c)

	// var common service.CommonService

	// data, exists := c.Get("token")
	// if !exists {
	// 	res := &utils.Response{Code: 1, Msg: "尚未登入，請進行登入後借用"}
	// 	res.Json(c)
	// 	return
	// }
	// tokenData := data.(*TokenData)
	// checkCode := common.GetCheckCode(tokenData.UserId)
	// res := &utils.Response{Code: 0, Msg: "", Data: checkCode}
	// res.Json(c)
}

func GetDashboardInfo(c *gin.Context) {
	fmt.Println(c.FullPath())
	var rsa entity.RSA
	hardwarekey := c.Param("hardwarekey")
	ciphertext := c.Param("ciphertext")
	privateKey := rsa.FindPrivateKey()
	cipherByte, _ := hex.DecodeString(ciphertext)
	sourceData := RsaDecrypt(cipherByte, []byte(privateKey))
	log.Println(string(sourceData))
	verifyText := hardwarekey + "easyweb"
	if verifyText == string(sourceData) {
		res := &utils.Response{Code: 0, Msg: "Success", Data: deviceInfoResponseArray[order]}
		order++
		if order >= 4 {
			order = 0
		}
		res.Json(c)
	} else {
		res := &utils.Response{Code: 1, Msg: "Mismatch"}
		res.Json(c)
	}
}

func RsaDecrypt(ciphertext, keyBytes []byte) []byte {

	block, _ := pem.Decode(keyBytes)
	if block == nil {
		panic(errors.New("private key error!"))
	}

	priv, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		panic(err)
	}
	// 解密
	data, err := rsa.DecryptPKCS1v15(rand.Reader, priv, ciphertext)
	if err != nil {
		panic(err)
	}
	return data
}
