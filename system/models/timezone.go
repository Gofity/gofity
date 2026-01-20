package models

type Timezone struct {
	RowID

	CountryCode string   `json:"countryCode" gorm:"uniqueIndex:idx_code_timezoneid;index;column:countryCode;size:2;not null"` // Country Code
	Country     *Country `json:"country" gorm:"foreignKey:CountryCode;references:Code;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	TimeZoneID  string   `json:"timezoneId" gorm:"uniqueIndex:idx_code_timezoneid;index;column:timezoneId;size:200;not null"` // Timezone ID (name)
	GMTOffset   float64  `json:"gmtOffset" gorm:"index;column:gmtOffset;type:float;not null"`                                 // GMT offset 1. Jan
	DSTOffset   float64  `json:"dstOffset" gorm:"index;column:dstOffset;type:float;not null"`                                 // DST offset 1. Jul
	RawOffset   float64  `json:"rawOffset" gorm:"index;column:rawOffset;type:float;not null"`                                 // Raw Offset (independant of DST)

	SoftDelete
	Timestamps
}
