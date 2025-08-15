package service

import (
	"encoding/json"
	"errors"
	. "hmi_plc_borrow_return_backend/constant"
	. "hmi_plc_borrow_return_backend/db"
	"hmi_plc_borrow_return_backend/entity"
	. "hmi_plc_borrow_return_backend/error"
	"time"

	"gorm.io/gorm"
)

type PlcService struct{}

func (service *PlcService) FindDeviceList() ([]entity.PlcDevice, error) {
	var plcDevice entity.PlcDevice
	var plcCustomField entity.PlcCustomField
	deviceList, error := plcDevice.FindDeviceList()
	if error != nil {
		return nil, error
	}
	for index, device := range deviceList {
		plcCustomField.PlcId = device.Id
		customFields, error :=plcCustomField.FindPlcCustomFieldList()
		if error != nil {
			return nil, error
		}
		deviceList[index].CustomFields = customFields
	}	
	return deviceList, error
}

func (service *PlcService) FindDevice(device entity.PlcDevice) (entity.PlcDevice, error) {
	result, error := device.FindDevice()
	return result, error
}

func (service *PlcService) FindDeviceBySerialNumber(device entity.PlcDevice) (entity.PlcDevice, error) {
	var plcCustomField entity.PlcCustomField
	device, error := device.FindDeviceBySerialNumber()
	if error != nil {
		return device, error
	}

	plcCustomField.PlcId = device.Id
	customFields, error :=plcCustomField.FindPlcCustomFieldList()
	device.CustomFields = customFields
	
	return device, error
}

func (service *PlcService) FindBorrowedList(userId int) ([]entity.PlcDevice, error) {
	var entity entity.PlcDevice
	entity.UserId = userId
	result, error := entity.FindBorrowedList()
	return result, error
}

func (service *PlcService) AddDevice(device entity.PlcDevice, userId int) error {
	result := Db.Transaction(func(tx *gorm.DB) error {
		device.CreatedTime = time.Now()
		device.UpdatedTime = time.Now()
		device.Enable = true
		if err := tx.Create(&device).Error; err != nil {
			return err
		}

		for index := range device.CustomFields {
			device.CustomFields[index].PlcId = device.Id
		}

		if len(device.CustomFields) != 0  {
			if err := tx.Save(&device.CustomFields).Error; err != nil{
				return err
			}
		}

		event := entity.Event{
			DeviceType:  1,
			DeviceId:    device.Id,
			UserId:      userId,
			ActionId:    Add,
			CreatedTime: time.Now(),
		}
		if err := tx.Create(&event).Error; err != nil {
			return err
		}
		backup, _ := json.Marshal(device)
		history := entity.DeviceHistory{
			EventId: event.Id,
			Backup: string(backup),
			CreatedTime: time.Now(),
		}
		if err := tx.Create(&history).Error; err != nil {
			return err
		}
		return nil
	})
	return result
}

func (service *PlcService) UpdateDevice(device entity.PlcDevice, userId int) error {
	result := Db.Transaction(func(tx *gorm.DB) error {
		device.UpdatedTime = time.Now()
		if err := tx.Save(&device).Error; err != nil {
			return err
		}

		tx.Delete(&entity.PlcCustomField{}, "plc_id = ?", device.Id)
		
		for index := range device.CustomFields {
			device.CustomFields[index].PlcId = device.Id
		}
		if(device.CustomFields != nil && len(device.CustomFields) != 0){
			if err := tx.Save(&device.CustomFields).Error; err != nil {
				return err
			}
		}

		event := entity.Event{
			DeviceType:  1,
			DeviceId:    device.Id,
			UserId:      userId,
			ActionId:    Update,
			CreatedTime: time.Now(),
		}
		if err := tx.Create(&event).Error; err != nil {
			return err
		}
		backup, _ := json.Marshal(device)
		history := entity.DeviceHistory{
			EventId: event.Id,
			Backup: string(backup),
			CreatedTime: time.Now(),
		}
		if err := tx.Create(&history).Error; err != nil {
			return err
		}
		return nil
	})
	return result
}

func (service *PlcService) DeleteDevice(device entity.PlcDevice, userId int) error {
	result := Db.Transaction(func(tx *gorm.DB) error {
		var user entity.User
		user.Id = userId
		tx.Select("checkcode").Find(&user)
		if device.CheckCode != user.CheckCode {
			return ErrCheckCodeNotEqual{Msg: "驗證碼錯誤"}
		}
		device.Enable = false
		device.UpdatedTime = time.Now()
		if err := tx.Model(device).Update("enable", device.Enable).Error; err != nil {
			return err
		}
		
		event := entity.Event{
			DeviceType:  1,
			DeviceId:    device.Id,
			UserId:      userId,
			ActionId:    Delete,
			CreatedTime: time.Now(),
		}
		if err := tx.Create(&event).Error; err != nil {
			return err
		}
		return nil
	})
	return result
}

func (service *PlcService) BorrowDevice(device entity.PlcDevice, userId int) error {
	result := Db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Find(&device).Error; err != nil {
			return err
		}
		if device.Status != 0 {
			return errors.New("此設備已經被借出")
		}
		device.UserId = userId
		device.Status = 1
		if err := tx.Model(device).Select("status", "user_id").Updates(device).Error; err != nil {
			return err
		}
		event := entity.Event{
			DeviceType:  1,
			DeviceId:    device.Id,
			UserId:      userId,
			ActionId:    Borrow,
			CreatedTime: time.Now(),
		}
		if err := tx.Create(&event).Error; err != nil {
			return err
		}
		return nil
	})
	return result
}

func (service *PlcService) ReturnDevice(device entity.PlcDevice, userId int) error {
	result := Db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Find(&device).Error; err != nil {
			return err
		}
		if device.Status != 1 {
			return errors.New("此設備已經歸還")
		}
		if device.UserId != userId {
			return errors.New("不是借用者無法進行歸還")
		}
		device.UserId = 0
		device.Status = 0
		if err := tx.Model(device).Select("status", "user_id").Updates(device).Error; err != nil {
			return err
		}
		event := entity.Event{
			DeviceType:  1,
			DeviceId:    device.Id,
			UserId:      userId,
			ActionId:    Return,
			CreatedTime: time.Now(),
		}
		if err := tx.Create(&event).Error; err != nil {
			return err
		}
		return nil
	})
	return result
}
