package db

import "time"

type User struct {
	ID       uint   `gorm:"primaryKey"`
	Email    string `gorm:"uniqueIndex;not null"`
	UUID     string // vmess / vless
	Password string // trojan
	Protocol string `gorm:"not null"` // vmess, vless, trojan
	Flow     string // vless only
	Security string // vmess only

	Download int64 `gorm:"default:0"`
	Upload   int64 `gorm:"default:0"`
	Traffic  int64 `gorm:"default:-1"` // bytes; -1 = unlimited

	Active    bool       `gorm:"default:true"`
	CreatedAt time.Time
	ExpireAt  *time.Time
}
