package models

type AccountEmail struct {
	RowID

	AccountID  uint64   `json:"accountId" gorm:"index;column:accountId;not null"`
	Account    *Account `json:"account" gorm:"foreignKey:AccountID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Email      string   `json:"email" gorm:"uniqueIndex;column:email;size:250"`
	IsVerified bool     `json:"isVerified" gorm:"index;column:isVerified"`
	IsActive   bool     `json:"isActive" gorm:"index;column:isActive"`
	IsDefault  bool     `json:"isDefault" gorm:"index;column:isDefault"`
	CanLogin   bool     `json:"CanLogin" gorm:"index;column:CanLogin"`

	Timestamps
}
