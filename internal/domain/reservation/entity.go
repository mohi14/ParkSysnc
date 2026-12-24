package reservation

import "gorm.io/gorm"

const (
	ReservationStatusActive    = "active"
	ReservationStatusCompleted = "completed"
	ReservationStatusCancelled = "cancelled"
)

type Reservation struct {
	gorm.Model
	UserID        uint    `json:"user_id" gorm:"not null" validate:"required"`
	ParkingZoneID uint    `json:"parking_zone_id" gorm:"not null" validate:"required"`
	StartTime     string  `json:"start_time" gorm:"type:datetime;not null" validate:"required"`
	EndTime       string  `json:"end_time" gorm:"type:datetime;not null" validate:"required"`
	TotalPrice    float64 `json:"total_price" gorm:"type:decimal(10,2);not null" validate:"required,gt=0"`
	LicensePlate  string  `json:"license_plate" gorm:"type:varchar(20);not null" validate:"required"`
	Status        string  `json:"status" gorm:"type:varchar(20);not null;default:active" validate:"required,oneof=active completed cancelled"`
}
