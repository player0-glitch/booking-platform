package booking

type AllocationStatus string

const (
	AllocationStatusHeld   AllocationStatus = "held"
	AllocationStatusActive AllocationStatus = "active"
	//to release a resource from booking check status AND time
	//or release when declining booking
	AllocationStatusReleased AllocationStatus = "released"
)

type BookingStatus string

const (
	BookingDeclined    BookingStatus = "declined"
	BookingCancelled   BookingStatus = "cancelled"
	BookingExpired     BookingStatus = "expired"
	BookingRescheduled BookingStatus = "rescheduled"
	// can block inventory
	BookingPending   BookingStatus = "pending"
	BookingConfirmed BookingStatus = "confirmed"
)

type RecurrenceFrequency string

const (
	Daily   RecurrenceFrequency = "daily"
	Weekly  RecurrenceFrequency = "Weekly"
	Monthly RecurrenceFrequency = "Monthly"
)
