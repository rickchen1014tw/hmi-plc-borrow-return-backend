package entity

import (
	. "hmi_plc_borrow_return_backend/db"
	"time"

	"gorm.io/gorm"
)

type DeviceHistory struct {
	Id    int `gorm:"column:id" json:"id" form:"id"`
	EventId int `gorm:"column:event_id" json:"eventId" form:"eventId"`
	Backup string `gorm:"column:backup" json:"backup" form:"backup"`
	CreatedTime time.Time `gorm:"column:created_time" json:"createdTime" form:"createdTime"`
}

func (DeviceHistory) TableName() string {
	return "device_history"
}

func (deviceHistory *DeviceHistory) FindDeviceHistoryByEventId() (DeviceHistory, error) {
	var history DeviceHistory
	result := Db.Where("event_id = ?", deviceHistory.EventId).Find(&history)
	return history, result.Error
}

func (deviceHistory *DeviceHistory) Insert() *gorm.DB {
	return Db.Create(deviceHistory)
}
