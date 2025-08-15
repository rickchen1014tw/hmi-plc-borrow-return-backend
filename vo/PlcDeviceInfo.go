package vo

import "time"

type PlcCustomField struct {
	Id            int    `json:"id" form:"id" copier:"must"`
	PlcId         int    `json:"plcId" form:"plcId" copier:"must"`
	Type          int    `json:"type" form:"type" copier:"must"`
	Key           string `json:"key" form:"key" copier:"must"`
	Value         string `json:"value" form:"value" copier:"must"`
	FileName      string `json:"filename" form:"filename" copier:"-"`
	DownloadCount int    `json:"downloadCount" form:"downloadCount" copier:"-"`
}

type PlcDeviceInfo struct {
	Id             int              `gorm:"column:id" json:"id" form:"id" copier:"must"`
	SerialNumber   string           `gorm:"column:serial_number" json:"serialNumber" form:"serialNumber" copier:"must"`
	Brand          string           `gorm:"column:brand" json:"brand" form:"brand" copier:"must"`
	ModelName      string           `gorm:"column:model_name" json:"modelName" form:"modelName" copier:"must"`
	Type           int              `gorm:"column:type" json:"type" form:"type" copier:"must"`
	Nickname       string           `gorm:"column:nickname" json:"nickname" form:"nickname" copier:"must"`
	Protocol       string           `gorm:"column:protocol" json:"protocol" form:"protocol" copier:"must"`
	Ownership      string           `gorm:"column:ownership" json:"ownership" form:"ownership" copier:"must"`
	Status         int              `gorm:"column:status" json:"status" form:"status" copier:"must"`
	UserId         int              `gorm:"column:user_id" json:"userId" form:"userId" copier:"must"`
	Location       string           `gorm:"column:location" json:"location" form:"location" copier:"must"`
	PropertyNumber string           `gorm:"column:property_number" json:"propertyNumber" form:"propertyNumber" copier:"must"`
	Description    string           `gorm:"column:description" json:"description" form:"description" copier:"must"`
	UserName       string           `gorm:"column:username;<-:false" json:"userName" copier:"must"`
	Enable         bool             `gorm:"column:enable" json:"enable" copier:"must"`
	CustomFields   []PlcCustomField `json:"customFields" form:"customFields" copier:"must"`
	CreatedTime    time.Time        `gorm:"column:created_time" json:"createdTime" form:"createdTime" copier:"must"`
	UpdatedTime    time.Time        `gorm:"column:updated_time" json:"updatedTime" form:"updatedTime" copier:"must"`
}
