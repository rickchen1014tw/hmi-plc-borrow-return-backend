package entity

import (
	. "hmi_plc_borrow_return_backend/db"
	"time"

	"gorm.io/gorm"
)

type Event struct {
	Id          int       `gorm:"column:id" json:"id" form:"id"`
	DeviceType  int       `gorm:"column:device_type" json:"deviceType" form:"deviceType"`
	DeviceId    int       `gorm:"column:device_id" json:"deviceId" form:"deviceId"`
	UserId      int       `gorm:"column:user_id" json:"userId" form:"userId"`
	ActionId    int       `gorm:"column:action_id" json:"actionId" form:"actionId"`
	CreatedTime time.Time `gorm:"column:created_time" json:"createdTime" form:"createdTime"`
	ActionName  string    `gorm:"-" json:"actionName"`
	ActionTime  string    `gorm:"-" json:"actionTime"`
	UserName    string    `gorm:"column:username;<-:false" json:"userName"`
	History DeviceHistory `gorm:"-" json:"history" `
}

func (Event) TableName() string {
	return "event"
}

func (event *Event) FindEventListByDeviceTypeAndDeviceId() ([]Event, error) {
	var eventList []Event
	//result := Db.Where("device_type = ? AND device_id = ?", event.DeviceType, event.DeviceId).Order("created_time desc").Find(&eventList)
	result := Db.Raw("select event.id, event.device_type, event.device_id, event.user_id, event.action_id, event.created_time, user.username from (select * from event where device_type = ? and device_id = ?) as event left join user on event.user_id = user.id order by created_time desc", event.DeviceType, event.DeviceId).
		Scan(&eventList)
	return eventList, result.Error
}

func (event *Event) Insert() *gorm.DB {
	return Db.Create(event)
}
