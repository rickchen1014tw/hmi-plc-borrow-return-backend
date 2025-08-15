package entity

import (
	"hmi_plc_borrow_return_backend/db"
	"time"

	"gorm.io/gorm"
)

type User struct {
	Id        int       `gorm:"column:id" json:"id"`
	Username  string    `gorm:"column:username" json:"username"`
	Password  string    `gorm:"-" json:"password"`
	Nickname  string    `gorm:"column:nickname" json:"nickname"`
	LoginTime time.Time `gorm:"column:login_time" json:"loginTime" form:"loginTime"`
	CheckCode string    `gorm:"column:checkcode"`
	BarCode   string    `gorm:"column:barcode"`
	CreatedTime time.Time `gorm:"column:created_time" json:"createdTime" form:"createdTime"`
	UpdatedTime time.Time `gorm:"column:updated_time" json:"updatedTime" form:"updatedTime"`
}

func (User) TableName() string {
	return "user"
}

func (user *User) Login() (b *User) {
	b = new(User)
	db.Db.Where("username = ? ", user.Username).First(b)
	return
}

func (user *User) UpdateCheckCode() *gorm.DB {
	return db.Db.Model(&user).Update("checkcode", user.CheckCode)
}
