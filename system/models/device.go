package models

import "time"

type Device struct {
	RowID

	Token          string    `json:"token" gorm:"uniqueIndex;column:token;size:150;not null"`
	UserAgent      string    `json:"userAgent" gorm:"index;column:userAgent;type:text"`
	IpAddress      string    `json:"ipAddress" gorm:"index;column:ipAddress;size:100"`
	BrowserName    string    `json:"browserName" gorm:"index;column:browserName;size:100"`
	BrowserVersion string    `json:"browserVersion" gorm:"index;column:browserVersion;size:50"`
	OsName         string    `json:"osName" gorm:"index;column:osName;size:100"`
	OsVersion      string    `json:"osVersion" gorm:"index;column:osVersion;size:50"`
	IsMobile       bool      `json:"isMobile" gorm:"index;column:isMobile;not null;default:false"`
	IsDesktop      bool      `json:"isDesktop" gorm:"index;column:isDesktop;not null;default:false"`
	IsTablet       bool      `json:"isTablet" gorm:"index;column:isTablet;not null;default:false"`
	IsBot          bool      `json:"isBot" gorm:"index;column:isBot;not null;default:false"`
	LastAccess     time.Time `json:"lastAccess" gorm:"index;column:lastAccess"`

	Timestamps
}
