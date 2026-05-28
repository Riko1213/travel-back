package model

type DashboardStats struct {
	TotalUsers      int64     `json:"total_users"`
	TotalBookings   int64     `json:"total_bookings"`
	TotalRevenue    float64   `json:"total_revenue"`
	PendingPayments int64     `json:"pending_payments"`
	RecentBookings  []Booking `json:"recent_bookings"`
}
