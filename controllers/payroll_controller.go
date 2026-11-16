package controllers

import (
	"fmt"
	"net/http"
	"strings"

	"barbershop-backend/config"
	"barbershop-backend/models"
	"github.com/gin-gonic/gin"
)

// GetAdminPayroll mengambil rekap gaji & komisi barber langsung dari database
func GetAdminPayroll(c *gin.Context) {
	monthQuery := strings.ToLower(strings.TrimSpace(c.Query("month")))
	yearQuery := strings.TrimSpace(c.Query("year"))

	var payrollList []gin.H
	var totalOmzet float64 = 0
	var totalGaji float64 = 0

	monthMap := map[string]string{
		"januari": "01", "january": "01",
		"februari": "02", "february": "02",
		"maret": "03", "march": "03",
		"april": "04",
		"mei": "05", "may": "05",
		"juni": "06", "june": "06",
		"juli": "07", "july": "07",
		"agustus": "08", "august": "08",
		"september": "09",
		"oktober": "10", "october": "10",
		"november": "11",
		"december": "12", "desember": "12",
	}

	var monthNum string
	if val, exists := monthMap[monthQuery]; exists {
		monthNum = val
	} else if len(monthQuery) == 1 {
		monthNum = "0" + monthQuery
	} else if len(monthQuery) == 2 {
		monthNum = monthQuery
	}

	// 1. Ambil semua data barber dari database
	var barbers []models.Barber
	if err := config.DB.Find(&barbers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gagal mengambil data barber dari database",
		})
		return
	}

	// 2. Looping tiap barber untuk menghitung total layanan dan omzet
	for _, barber := range barbers {
		var totalServices int64
		var grossRevenue float64 = 0

		// --- QUERY 1: HITUNG JUMLAH LAYANAN (COUNT) ---
		countQuery := config.DB.Model(&models.Booking{}).
			Where("barber_id = ? AND (status = ? OR status = ? OR LOWER(status) = ?)", barber.ID, "completed", "COMPLETED", "completed")

		if monthNum != "" && yearQuery != "" {
			datePattern := fmt.Sprintf("%s-%s%%", yearQuery, monthNum)
			countQuery = countQuery.Where("created_at LIKE ?", datePattern)
		}
		countQuery.Count(&totalServices)

		// --- QUERY 2: AMBIL HARGA DARI TABEL SERVICES BERDASARKAN JUMLAH LAYANAN SELESAI ---
		// Jika setiap booking diasumsikan bernilai tetap atau mengambil harga rata-rata dari tabel services
		var servicePrice float64 = 50000 // Nilai default per layanan (bisa disesuaikan dengan harga di tabel services Anda)
		
		// Cek apakah ada data di tabel services untuk mengambil harga riil
		type Result struct {
			Price float64
		}
		var res Result
		// Mengambil harga dari layanan pertama yang ada di database sebagai patokan jika service_id tidak tercatat di bookings
		config.DB.Table("services").Select("price").Limit(1).Scan(&res)
		if res.Price > 0 {
			servicePrice = res.Price
		}

		grossRevenue = float64(totalServices) * servicePrice

		// Kalkulasi komisi (default 50%)
		commissionRate := 50.0
		netSalary := grossRevenue * (commissionRate / 100)

		totalOmzet += grossRevenue
		totalGaji += netSalary

		// Masukkan key ganda untuk antisipasi frontend
		payrollList = append(payrollList, gin.H{
			"id":              barber.ID,
			"name":            barber.Name,
			"total_services":  totalServices,
			"totalServices":   totalServices,
			"gross_revenue":   grossRevenue,
			"grossRevenue":    grossRevenue,
			"commission":      commissionRate,
			"commission_rate": commissionRate,
			"net_salary":      netSalary,
			"netSalary":       netSalary,
			"status":          "completed",
		})
	}

	// 3. Kirim response JSON ke Frontend
	c.JSON(http.StatusOK, gin.H{
		"total_omzet":           totalOmzet,
		"totalOmzet":            totalOmzet,
		"total_gaji":            totalGaji,
		"totalGaji":             totalGaji,
		"total_overall_revenue": totalOmzet,
		"total_overall_salary":  totalGaji,
		"data":                  payrollList,
	})
}