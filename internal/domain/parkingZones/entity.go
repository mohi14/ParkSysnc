package parkingzones

import "gorm.io/gorm"

const (
	ZoneTypeGeneral    = "general"
	ZoneTypeEVCharging = "ev_charging"
	ZoneTypeCovered    = "covered"
)

type ParkingZone struct {
	gorm.Model
	Name          string  `json:"name" gorm:"type:varchar(255);not null" validate:"required"`
	Type          string  `json:"type" gorm:"type:varchar(20);not null" validate:"required,oneof=general ev_charging covered"`
	TotalCapacity int     `json:"total_capacity" gorm:"not null" validate:"required,gt=0"`
	PricePerHour  float64 `json:"price_per_hour" gorm:"type:decimal(10,2);not null" validate:"required,gt=0"`
}
