package vo

import "time"

type HmiCustomField struct {
	Id            int    `json:"id" form:"id" copier:"must"`
	HmiId         int    `json:"hmiId" form:"hmiId" copier:"must"`
	Type          int    `json:"type" form:"type" copier:"must"`
	Key           string `json:"key" form:"key" copier:"must"`
	Value         string `json:"value" form:"value" copier:"must"`
	FileName      string `json:"filename" form:"filename" copier:"-"`
	DownloadCount int    `json:"downloadCount" form:"downloadCount" copier:"-"`
}

type HmiDeviceInfo struct {
	Id           int              `json:"id" form:"id" copier:"must"`
	SerialNumber string           `json:"serialNumber" form:"serialNumber" copier:"must"`
	ModelName    string           `json:"modelName" form:"modelName" copier:"must"`
	HwKey        string           `json:"hwKey" form:"hwKey" copier:"must"`
	MacAddress   string           `json:"macAddress" form:"macAddress" copier:"must"`
	Nickname     string           `json:"nickname" form:"nickname" copier:"must"`
	Ownership    string           `json:"ownership" form:"ownership" copier:"must"`
	Status       int              `json:"status" form:"status" copier:"must"`
	UserId       int              `json:"userId" form:"userId" copier:"must"`
	Codesys      int              `json:"codesys" form:"codesys" copier:"must"`
	Location     string           `json:"location" form:"location" copier:"must"`
	Description  string           `json:"description" form:"description" copier:"must"`
	UserName     string           `json:"userName" copier:"must"`
	Enable       bool             `json:"enable" form:"enable" form:"enable" copier:"must"`
	CustomFields []HmiCustomField `json:"customFields" form:"customFields" copier:"must"`
	CreatedTime  time.Time        `gorm:"column:created_time" json:"createdTime" form:"createdTime" copier:"must"`
	UpdatedTime  time.Time        `gorm:"column:updated_time" json:"updatedTime" form:"updatedTime" copier:"must"`
}
