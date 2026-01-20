package models

type Config struct {
	Platform string `json:"platform" gorm:"primaryKey;column:platform"`

	Timestamps
}
