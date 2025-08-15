package entity

import (
	. "hmi_plc_borrow_return_backend/db"
	"time"

	"gorm.io/gorm"
)

type HmiDevice struct {
	Id           int    `gorm:"column:id" json:"id" form:"id"`
	SerialNumber string `gorm:"column:serial_number" json:"serialNumber" form:"serialNumber"`
	ModelName    string `gorm:"column:model_name" json:"modelName" form:"modelName"`
	HwKey        string `gorm:"column:hw_key" json:"hwKey" form:"hwKey"`
	MacAddress   string `gorm:"column:mac_address" json:"macAddress" form:"macAddress"`
	Nickname     string `gorm:"column:nickname" json:"nickname" form:"nickname"`
	Ownership    string `gorm:"column:ownership" json:"ownership" form:"ownership"`
	Status       int    `gorm:"column:status" json:"status" form:"status"`
	UserId       int    `gorm:"column:user_id" json:"userId" form:"userId"`
	Codesys      int    `gorm:"column:codesys" json:"codesys" form:"codesys"`
	Location     string `gorm:"column:location" json:"location" form:"location"`
	Description  string `gorm:"column:description" json:"description" form:"description"`
	CheckCode    string `gorm:"-" form:"checkCode"`
	UserName     string `gorm:"column:username;<-:false" json:"userName"`
	Enable       bool	  `gorm:"column:enable" json:"enable" form:"enable"`
	CustomFields []HmiCustomField `gorm:"-" json:"customFields" form:"customFields"`
	CreatedTime time.Time `gorm:"column:created_time" json:"createdTime" form:"createdTime"`
	UpdatedTime time.Time `gorm:"column:updated_time" json:"updatedTime" form:"updatedTime"`
}

func (HmiDevice) TableName() string {
	return "hmi_device"
}

func (device *HmiDevice) FindDeviceList() ([]HmiDevice, error) {
	var deviceList []HmiDevice
	result := Db.Table("hmi_device").
		Select("hmi_device.id, hmi_device.serial_number, hmi_device.model_name, hmi_device.hw_key,hmi_device.mac_address,hmi_device.nickname,hmi_device.ownership,hmi_device.status,hmi_device.user_id,hmi_device.codesys,hmi_device.location,hmi_device.description,hmi_device.enable,hmi_device.created_time, hmi_device.updated_time,user.username").
		Joins("left join user on hmi_device.user_id = user.id").
		Where("hmi_device.enable = ?", "1").
		Scan(&deviceList)
	// result := Db.Find(&deviceList)
	return deviceList, result.Error
}

func (device *HmiDevice) FindDevice() (HmiDevice, error) {
	var resultDevice HmiDevice
	result := Db.Table("hmi_device").
	Select("hmi_device.id, hmi_device.serial_number, hmi_device.model_name, hmi_device.hw_key,hmi_device.mac_address,hmi_device.nickname,hmi_device.ownership,hmi_device.status,hmi_device.user_id,hmi_device.codesys,hmi_device.location,hmi_device.description,hmi_device.enable,hmi_device.created_time, hmi_device.updated_time,user.username").
	Joins("left join user on hmi_device.user_id = user.id").
	Where("hmi_device.enable = ? and hmi_device.id = ?", "1", device.Id).
	First(&resultDevice)
	return resultDevice, result.Error
}

func (device *HmiDevice) FindDeviceBySerialNumber() (HmiDevice, error) {
	var resultDevice HmiDevice
	result := Db.Table("hmi_device").
	Select("hmi_device.id, hmi_device.serial_number, hmi_device.model_name, hmi_device.hw_key,hmi_device.mac_address,hmi_device.nickname,hmi_device.ownership,hmi_device.status,hmi_device.user_id,hmi_device.codesys,hmi_device.location,hmi_device.description,hmi_device.enable,hmi_device.created_time, hmi_device.updated_time,user.username").
	Joins("left join user on hmi_device.user_id = user.id").
	Where("hmi_device.enable = ? and hmi_device.serial_number = ?", "1", device.SerialNumber).
	First(&resultDevice)
	return resultDevice, result.Error
}

func (device *HmiDevice) FindBorrowedList() ([]HmiDevice, error) {
	var deviceList []HmiDevice
	result := Db.Where("status = ? AND user_id = ?", "1", device.UserId).Find(&deviceList)
	return deviceList, result.Error
}

func (device *HmiDevice) UpdateAll() *gorm.DB {
	return Db.Save(device)
}

func (device *HmiDevice) UpdateStatusAndUserId() *gorm.DB {
	return Db.Model(device).Select("status", "user_id").Updates(device)
}

func (device *HmiDevice) UpdateEnableById() error {
	result := Db.Model(device).Select("enable", "updated_Time").Updates(HmiDevice{Enable: device.Enable, UpdatedTime: device.UpdatedTime})
	return result.Error
}	

func (device *HmiDevice) Insert() *gorm.DB {
	return Db.Create(device)
}
