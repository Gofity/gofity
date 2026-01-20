package models

type AccountConfig struct {
	RowID

	AccountID uint64   `json:"accountId" gorm:"primaryKey;column:accountId"`
	Account   *Account `json:"account" gorm:"foreignKey:AccountID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`

	Timestamps
}
