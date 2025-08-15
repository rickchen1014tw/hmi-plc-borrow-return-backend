package entity

import (
	. "hmi_plc_borrow_return_backend/db"
)

type PlcCustomField struct {
	Id    int `gorm:"column:id" json:"id" form:"id"`
	PlcId int `gorm:"column:plc_id" json:"plcId" form:"plcId"`
	Type int `gorm:"column:type" json:"type" form:"type"`
	Key   string `gorm:"column:key" json:"key" form:"key"`
	Value string `gorm:"column:value" json:"value" form:"value"`
}

func (PlcCustomField) TableName() string {
	return "plc_custom_field"
}

func (customField *PlcCustomField) FindPlcCustomFieldList() ([]PlcCustomField, error) {
	var customFieldList []PlcCustomField
	result := Db.Where("plc_id = ?", customField.PlcId).Find(&customFieldList)
	return customFieldList, result.Error

}
