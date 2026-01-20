package models

import "github.com/Gofity/dbo"

type Account struct {
	RowID

	ParentID    dbo.Null[uint64] `json:"parentId" gorm:"index;column:parentId"`
	Parent      *Account         `json:"parent" gorm:"foreignKey:ParentID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL"`
	FirstName   string           `json:"firstName" gorm:"index;column:firstName;size:100;not null"`
	LastName    string           `json:"lastName" gorm:"index;column:lastName;size:100;not null"`
	OtherNames  dbo.Null[string] `json:"otherNames" gorm:"index;column:otherNames;size:200"`
	DisplayName dbo.Null[string] `json:"displayName" gorm:"index;column:displayName;size:250"`
	Gender      string           `json:"gender" gorm:"index;column:gender;size:3;not null;default:M"`
	Username    dbo.Null[string] `json:"username" gorm:"uniqueIndex;column:username;size:100"`
	Status      string           `json:"status" gorm:"index;column:status;size:50;not null;default:PENDING"`
	IsHidden    bool             `json:"isHidden" gorm:"index;column:isHidden;size:50;not null"`
	IsReadonly  bool             `json:"isReadonly" gorm:"index;column:isReadonly"`
	// IsEmailVerified bool             `json:"isEmailVerified" gorm:"index;column:isEmailVerified"`
	// IsPhoneVerified bool             `json:"isPhoneVerified" gorm:"index;column:isPhoneVerified"`
	Type      string             `json:"type" gorm:"index;column:type;not null;size:50;default:USER"`
	DOB       *AccountDob        `json:"dob" gorm:"foreignKey:AccountID"`
	Config    *AccountConfig     `json:"config" gorm:"foreignKey:AccountID"`
	Locations []*AccountLocation `json:"locations" gorm:"foreignKey:AccountID"`
	// Vouchers        []*AccountVoucher  `json:"vouchers" gorm:"foreignKey:AccountID"`
	// Discounts       []*AccountDiscount `json:"discounts" gorm:"foreignKey:AccountID"`
	Email  string           `json:"email" gorm:"uniqueIndex;column:email;size:250"`
	Phone  string           `json:"phone" gorm:"uniqueIndex;column:phone;size:100"`
	RoleID dbo.Null[uint64] `json:"roleId" gorm:"index;column:roleId"`

	SoftDelete
	Timestamps
}
