package controllers

import (
	"fmt"
	"net/http"
	"time"

	"barbershop-backend/config"
	"barbershop-backend/models"

	"github.com/gin-gonic/gin"
)

// GET /api/admin/financial-report - Laporan keuangan berdasarkan transaksi selesai
func GetFinancialReport(c *gin.Context) {
	var bookings []models.Booking
	var totalRevenue float64

	// Ambil booking yang statusnya 'completed'
	err := config.DB.Preload("User").Preload("Barber").Preload("Service").
		Where("LOWER(status) = ?", "completed").
		Find(&bookings).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gagal mengambil data laporan keuangan: " + err.Error(),
		})
		return
	}

	fmt.Printf("[DEBUG] Jumlah transaksi selesai terbaca: %d\n", len(bookings))

	var formattedBookings []gin.H
	for _, b := range bookings {
		// Gunakan total_price riil dari database, fallback ke 50000 jika 0
		price := b.TotalPrice
		if price <= 0 {
			price = 50000.0
		}
		totalRevenue += price

		formattedBookings = append(formattedBookings, gin.H{
			"id":           b.ID,
			"user":         b.User,
			"barber":       b.Barber,
			"service":      b.Service,
			"booking_time": b.BookingTime,
			"status":       b.Status,
			"amount":       price,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengambil laporan keuangan",
		"data": gin.H{
			"total_revenue":      totalRevenue,
			"total_transactions": len(bookings),
			"transactions":       formattedBookings,
		},
	})
}

// GET /api/admin/barber-performance?month=YYYY-MM - Rekap total pelanggan & rating barber per bulan
func GetBarberPerformance(c *gin.Context) {
	monthQuery := c.Query("month") // Format: YYYY-MM
	if monthQuery == "" {
		monthQuery = time.Now().Format("2006-01")
	}

	var barbers []models.Barber
	if err := config.DB.Find(&barbers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data barber"})
		return
	}

	type BarberReport struct {
		BarberID       uint    `json:"barber_id"`
		BarberName     string  `json:"barber_name"`
		TotalCustomers int64   `json:"total_customers"`
		AverageRating  float64 `json:"average_rating"`
	}

	var reports []BarberReport

	for _, b := range barbers {
		var count int64
		// Hitung jumlah pelanggan (booking completed) pada bulan tersebut
		config.DB.Model(&models.Booking{}).
			Where("barber_id = ? AND LOWER(status) = ? AND booking_time LIKE ?", b.ID, "completed", monthQuery+"%").
			Count(&count)

		// Hitung rata-rata rating barber
		var avgRating float64
		config.DB.Model(&models.Review{}).
			Where("barber_id = ?", b.ID).
			Select("COALESCE(AVG(rating), 0)").
			Scan(&avgRating)

		reports = append(reports, BarberReport{
			BarberID:       b.ID,
			BarberName:     b.Name,
			TotalCustomers: count,
			AverageRating:  avgRating,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengambil laporan performa barber",
		"month":   monthQuery,
		"data":    reports,
	})
}