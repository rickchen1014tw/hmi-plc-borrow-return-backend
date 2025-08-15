package entity

import (
	. "hmi_plc_borrow_return_backend/db"
	"time"

	"gorm.io/gorm"
)

type PlcDevice struct {
	Id             int    `gorm:"column:id" json:"id" form:"id"`
	SerialNumber   string `gorm:"column:serial_number" json:"serialNumber" form:"serialNumber"`
	Brand          string `gorm:"column:brand" json:"brand" form:"brand"`
	ModelName      string `gorm:"column:model_name" json:"modelName" form:"modelName"`
	Type           int    `gorm:"column:type" json:"type" form:"type"`
	Nickname       string `gorm:"column:nickname" json:"nickname" form:"nickname"`
	Protocol       string `gorm:"column:protocol" json:"protocol" form:"protocol"`
	Ownership      string `gorm:"column:ownership" json:"ownership" form:"ownership"`
	Status         int    `gorm:"column:status" json:"status" form:"status"`
	UserId         int    `gorm:"column:user_id" json:"userId" form:"userId"`
	Location       string `gorm:"column:location" json:"location" form:"location"`
	PropertyNumber string `gorm:"column:property_number" json:"propertyNumber" form:"propertyNumber"`
	Description    string `gorm:"column:description" json:"description" form:"description"`
	CheckCode      string `gorm:"-" form:"checkCode"`
	UserName       string `gorm:"column:username;<-:false" json:"userName"`
	Enable         bool	  `gorm:"column:enable" json:"enable" form:"enable"`  
	CustomFields   []PlcCustomField `gorm:"-" json:"customFields" form:"customFields"`
	CreatedTime time.Time `gorm:"column:created_time" json:"createdTime" form:"createdTime"`
	UpdatedTime time.Time `gorm:"column:updated_time" json:"updatedTime" form:"updatedTime"`
}

func (PlcDevice) TableName() string {
	return "plc_device"
}

func (device *PlcDevice) FindDeviceList() ([]PlcDevice, error) {
	var deviceList []PlcDevice
	result := Db.Table("plc_device").
		Select("plc_device.id, plc_device.serial_number, plc_device.brand,plc_device.model_name,plc_device.type,plc_device.nickname,plc_device.protocol,plc_device.ownership,plc_device.status,plc_device.user_id,plc_device.location,plc_device.property_number,plc_device.description,plc_device.enable,plc_device.created_time,plc_device.updated_time,user.username").
		Joins("left join user on plc_device.user_id = user.id").
		Where("plc_device.enable = ?", "1").
		Scan(&deviceList)
	//result := Db.Find(&deviceList)
	return deviceList, result.Error
}

func (device *PlcDevice) FindDevice() (PlcDevice, error) {
	var resultDevice PlcDevice
	result := Db.Table("plc_device").
	Select("plc_device.id, plc_device.serial_number, plc_device.brand,plc_device.model_name,plc_device.type,plc_device.nickname,plc_device.protocol,plc_device.ownership,plc_device.status,plc_device.user_id,plc_device.location,plc_device.property_number,plc_device.description,plc_device.enable,plc_device.created_time,plc_device.updated_time,user.username").
	Joins("left join user on plc_device.user_id = user.id").
	Where("plc_device.enable = ? and plc_device.id = ?", "1", device.Id).
	First(&resultDevice)
	return resultDevice, result.Error
}

func (device *PlcDevice) FindDeviceBySerialNumber() (PlcDevice, error) {
	var resultDevice PlcDevice
	result := Db.Table("plc_device").
		Select("plc_device.id, plc_device.serial_number, plc_device.brand,plc_device.model_name,plc_device.type,plc_device.nickname,plc_device.protocol,plc_device.ownership,plc_device.status,plc_device.user_id,plc_device.location,plc_device.property_number,plc_device.description,plc_device.enable,plc_device.created_time,plc_device.updated_time,user.username").
		Joins("left join user on plc_device.user_id = user.id").
		Where("plc_device.enable = ? and plc_device.serial_number = ?", "1", device.SerialNumber).
		First(&resultDevice)
	return resultDevice, result.Error
}

func (device *PlcDevice) FindBorrowedList() ([]PlcDevice, error) {
	var deviceList []PlcDevice
	result := Db.Where("status = ? AND user_id = ?", "1", device.UserId).Find(&deviceList)
	return deviceList, result.Error
}

func (device *PlcDevice) UpdateAll() *gorm.DB {
	return Db.Save(device)
}

func (device *PlcDevice) UpdateStatusAndUserId() *gorm.DB {
	return Db.Model(device).Select("status", "user_id").Updates(device)
}

func (device *PlcDevice) UpdateEnableById() error {
	result := Db.Model(device).Select("enable", "updated_Time").Updates(HmiDevice{Enable: device.Enable, UpdatedTime: device.UpdatedTime})
	return result.Error
}	

func (device *PlcDevice) Insert() *gorm.DB {
	return Db.Create(device)
}
