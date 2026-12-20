package db

import (
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type DB struct {
	conn *gorm.DB
}

func New(dsn string) (*DB, error) {
	conn, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, err
	}
	if err := conn.AutoMigrate(&User{}); err != nil {
		return nil, err
	}
	return &DB{conn: conn}, nil
}

func (d *DB) CreateUser(user *User) error {
	return d.conn.Create(user).Error
}

func (d *DB) GetUser(email string) (*User, error) {
	var user User
	if err := d.conn.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (d *DB) GetAllUsers() ([]User, error) {
	var users []User
	return users, d.conn.Find(&users).Error
}

func (d *DB) GetActiveUsers() ([]User, error) {
	var users []User
	return users, d.conn.Where("active = ?", true).Find(&users).Error
}

func (d *DB) DeleteUser(email string) error {
	return d.conn.Where("email = ?", email).Delete(&User{}).Error
}

// AddUsage accumulates incremental traffic stats from xray (called with reset=true).
func (d *DB) AddUsage(email string, download, upload int64) error {
	return d.conn.Model(&User{}).
		Where("email = ?", email).
		Updates(map[string]any{
			"download": gorm.Expr("download + ?", download),
			"upload":   gorm.Expr("upload + ?", upload),
		}).Error
}

func (d *DB) SetActive(email string, active bool) error {
	return d.conn.Model(&User{}).Where("email = ?", email).Update("active", active).Error
}

func (d *DB) UpdateUUID(email, uuid string) error {
	return d.conn.Model(&User{}).Where("email = ?", email).Update("uuid", uuid).Error
}

func (d *DB) SetTraffic(email string, traffic int64) error {
	return d.conn.Model(&User{}).Where("email = ?", email).Update("traffic", traffic).Error
}

func (d *DB) SetExpiry(email string, expireAt *time.Time) error {
	return d.conn.Model(&User{}).Where("email = ?", email).Update("expire_at", expireAt).Error
}

func (d *DB) ResetUsage(email string) error {
	return d.conn.Model(&User{}).Where("email = ?", email).Updates(map[string]any{
		"download": 0,
		"upload":   0,
	}).Error
}

func (d *DB) ResetAllUsage() error {
	return d.conn.Model(&User{}).Where("1 = 1").Updates(map[string]any{
		"download": 0,
		"upload":   0,
	}).Error
}
