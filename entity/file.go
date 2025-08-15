package entity

import (
	. "hmi_plc_borrow_return_backend/db"
	"time"

	"gorm.io/gorm"
)

type File struct {
	Id          int    `gorm:"column:id" json:"id" form:"id"`
	Uuid        string `gorm:"column:uuid" json:"uuid" form:"uuid"`
	FileName    string `gorm:"column:file_name" json:"fileName" form:"fileName"`
	Size        int64  `gorm:"column:size" json:"size" form:"size"`
	File        []byte `gorm:"column:file" json:"file" form:"file"`
	DownloadCount int `gorm:"column:download_count" json:"downloadCount" form:"downloadCount"`
	Description string `gorm:"column:description" json:"description" form:"description"`
	CreatedTime time.Time `gorm:"column:created_time" json:"createdTime" form:"createdTime"`
	UpdatedTime time.Time `gorm:"column:updated_time" json:"updatedTime" form:"updatedTime"`
}

func (File) TableName() string {
	return "upload_file"
}

func (file *File) GetFile() (File, error) {
	result := Db.Where("uuid = ?", file.Uuid).First(file)
	return *file, result.Error
}

func (file *File) SetDownloadCountByUUID() error {
	result:= Db.Model(&File{}).Where("uuid = ?", file.Uuid).Update("download_count", file.DownloadCount)
	return result.Error
}

func (file *File) GetFileNameDownloadCountByUUID() (File, error) {
	result := Db.Select("file_name", "download_count").Where("uuid = ?", file.Uuid).First(file)
	return *file, result.Error
}

func (file *File) Insert() *gorm.DB {
	return Db.Create(file)
}
