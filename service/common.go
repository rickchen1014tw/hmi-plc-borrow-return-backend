package service

import (
	"fmt"
	"hmi_plc_borrow_return_backend/entity"
	"math/rand"
	"time"
)

type CommonService struct{}

func (CommonService) GetCheckCode(userId int) string {
	var user entity.User
	randomString := fmt.Sprintf("%04v", rand.New(rand.NewSource(time.Now().UnixNano())).Intn(10000))
	user.Id = userId
	user.CheckCode = randomString
	user.UpdateCheckCode()
	return randomString
}
