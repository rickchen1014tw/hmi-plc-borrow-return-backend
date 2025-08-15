package service

import (
	"hmi_plc_borrow_return_backend/entity"
	"io/ioutil"
	"mime/multipart"
	"time"

	"github.com/google/uuid"
)
type FileService struct{}

func (service *FileService) SaveUploadedFile(file *multipart.FileHeader ) (string, error) {
	var entity entity.File
	uuid := uuid.New()
	entity.Uuid = uuid.String()
	entity.FileName = file.Filename
	entity.Size = file.Size
	entity.DownloadCount = 0
	fileContent,_ := file.Open()
	byteContainer, err := ioutil.ReadAll(fileContent)
	if(err != nil) {
		return "", err
	}
	entity.File = byteContainer
	entity.UpdatedTime = time.Now()
	entity.CreatedTime = time.Now()
	entity.Insert()

	return entity.Uuid, err
}

func (service *FileService) GetFile(uuid string) (entity.File, error){
	var file entity.File
	file.Uuid = uuid
	file, err := file.GetFile()
	if(err != nil) {
		return file, err
	}
	file.DownloadCount = file.DownloadCount + 1
	err = file.SetDownloadCountByUUID()
	return file, err
}

func (service *FileService) GetFileNameDownloadCountByUUID(uuid string) (string, int, error){
	var file entity.File
	file.Uuid = uuid
	file, err := file.GetFileNameDownloadCountByUUID()
	if(err != nil) {
		return "", 0, err
	}
	return file.FileName, file.DownloadCount, nil
}
