package models

type AccountDob struct {
	AccountID uint64   `json:"accountId" gorm:"primaryKey;column:accountId"`
	Account   *Account `json:"account" gorm:"foreignKey:AccountID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Year      int      `json:"year" gorm:"index;column:year;not null"`
	Month     int      `json:"month" gorm:"index;column:month;not null"`
	Day       int      `json:"day" gorm:"index;column:day;not null"`
	HideYear  bool     `json:"showYear" gorm:"index;column:showYear;not null"`
	IsVisible bool     `json:"-" gorm:"index;column:isVisible;not null"`

	Timestamps
}
