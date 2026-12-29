package config

import "time"

/*
	Cấu hình liên quan đến API mở ra bên ngoài
*/

const (
	// ResourceExpired thời hạn tài nguyên mà API cần
	ResourceExpired = time.Hour * 24 * 90
	PlayForm        = "gfm3u8"
	PlayFormCloud   = "gofilm"
	PlayFormAll     = "gofilm$$$gfmu38"
	RssVersion      = "5.1"
)
