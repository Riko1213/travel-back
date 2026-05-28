package repository

import (
	"context"

	"github.com/Riko1213/travel/internal/model"
	"gorm.io/gorm"
)

type AdminRepository struct {
	db *gorm.DB
}

func NewAdminRepository(db *gorm.DB) *AdminRepository {
	return &AdminRepository{db: db}
}
func (r *AdminRepository) GetDashboardStats(ctx context.Context) (*model.DashboardStats, error) {

	var stats model.DashboardStats

	// 1. Total users
	r.db.WithContext(ctx).
		Table("users").
		Count(&stats.TotalUsers)

	// 2. Total bookings
	r.db.WithContext(ctx).
		Table("booking").
		Count(&stats.TotalBookings)

	// 3. Total revenue (only paid bookings)
	r.db.WithContext(ctx).
		Table("booking").
		Where("payment_status = ?", "paid").
		Select("COALESCE(SUM(total_amount),0)").
		Scan(&stats.TotalRevenue)

	// 4. Pending payments
	r.db.WithContext(ctx).
		Table("booking").
		Where("payment_status = ?", "pending").
		Count(&stats.PendingPayments)

	// 5. Recent bookings (last 5 or 10)
	var recent []model.Booking

	err := r.db.WithContext(ctx).
		Preload("User").
		Preload("Package").
		Order("created_at DESC").
		Limit(5).
		Find(&recent).Error

	if err != nil {
		return nil, err
	}

	stats.RecentBookings = recent

	return &stats, nil
}
