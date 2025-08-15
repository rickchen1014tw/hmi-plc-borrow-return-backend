package entity

import (
	. "hmi_plc_borrow_return_backend/db"
)

type HmiCustomField struct {
	Id    int `gorm:"column:id" json:"id" form:"id"`
	HmiId int `gorm:"column:hmi_id" json:"hmiId" form:"hmiId"`
	Type int `gorm:"column:type" json:"type" form:"type"`
	Key   string `gorm:"column:key" json:"key" form:"key"`
	Value string `gorm:"column:value" json:"value" form:"value"`
}

func (HmiCustomField) TableName() string {
	return "hmi_custom_field"
}

func (customField *HmiCustomField) FindHmiCustomFieldList() ([]HmiCustomField, error) {
	var customFieldList []HmiCustomField
	result := Db.Where("hmi_id = ?", customField.HmiId).Find(&customFieldList)
	return customFieldList, result.Error
}
