// Package booking is responsible for booking requests, booking occurences, approvals,
// rescheduling, cancellaion and expiry
package booking

import (
	"booking-platform/internal/core"
	"github.com/google/uuid"
	"time"
)

// Belongs to a concrete booking where business must allocate resources
type BookingAllocations struct {
	core.Base
	BookingID  uuid.UUID  `gorm:"type:uuid;foreignKey"`
	ResourceID *uuid.UUID `gorm:"type:uuid;foreignKey"`
	ServiceID  uuid.UUID  `gorm:"type:uuid;foreignKey"`

	BlockedFrom  time.Time
	BlockedUntil time.Time
	Exclusive    bool
	Quantity     int `gorm:"default:1"`
	Status       AllocationStatus
}

func (BookingAllocations) TableName() string {
	return "booking_allocations"
}

type Bookings struct {
	core.Base
	OrganisationID  uuid.UUID `gorm:"type:uuid;foreignKey"`
	CustomerID      uuid.UUID `gorm:"type:uuid;foreignKey"`
	ServiceID       uuid.UUID `gorm:"type:uuid;foreignKey"`
	StartAt         time.Time
	EndsAt          time.Time
	Notes           string
	DurationMinutes int
	TotalPriceMinor int64  `gorm:"type:int"`
	Currency        string `gorm:"type:char(3)"`
	ExpiresAt       *time.Time
	PartySize       int `gorm:"default:1"`
	Status          BookingStatus
	//Booking ID of original booking as this one was rescheduled
	//this is to cleanly preserve history
	RescheduledFromID *uuid.UUID `gorm:"type:uuid;index"`
}

func (Bookings) TableName() string {
	return "bookings"
}

type BookingSeries struct {
	core.Base
	OrganisationID uuid.UUID `gorm:"type:uuid;index"`
	CustomerID     uuid.UUID `gorm:"type:uuid;index"`
	ServiceID      uuid.UUID `gorm:"type:uuid;index"`
	Frequency      RecurrenceFrequency
	Interval       int
	RequestedCount *int
	Timezone       string
	StartsAt       time.Time
	EndsAt         *time.Time
}

func (BookingSeries) TableName() string {
	return "booking_series"
}
