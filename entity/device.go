package entity

type Device struct {
	SerialNumber string      `gorm:"column:serial_number" json:"serialNumber" form:"serialNumber"`
	Type         string      `json:"type"`
	Data         interface{} `json:"data"`
}
