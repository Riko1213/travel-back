package handler

import (
	"net/http"
	"strconv"

	"github.com/Riko1213/travel/internal/dto"
	"github.com/Riko1213/travel/internal/service"
	"github.com/Riko1213/travel/pkg/response"
	"github.com/gin-gonic/gin"
)

type BookingHandler struct {
	bookingService *service.BookingService
}

func NewBookingHandler(bookingService *service.BookingService) *BookingHandler {
	return &BookingHandler{bookingService: bookingService}
}

func (h *BookingHandler) Create(c *gin.Context) {
	var req dto.CreateBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	userIDValue, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "хэрэглэгчийн мэдээлэл олдсонгүй"})
		return
	}

	userID, ok := userIDValue.(int64)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "хэрэглэгчийн буруу төрөлтэй байна"})
		return
	}
	packageID, err := strconv.ParseInt(req.PackageID, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "алдаа гарлаа",
		})
		return
	}

	booking, err := h.bookingService.Create(c.Request.Context(), packageID, userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusCreated, gin.H{
		"message": "Амжилттай бүртгэгдлээ",
		"booking":    booking,
	})
}


func (h *BookingHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Бүүкын ID буруу байна")
		return
	}
	booking, err := h.bookingService.GetByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"booking": booking,
	})
}
func (h *BookingHandler) GetByMyPackageID(c *gin.Context) {
	packageID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Бүүкын ID буруу байна")
		return
	}
	userIDValue, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "хэрэглэгчийн мэдээлэл олдсонгүй"})
		return
	}
	userID, ok := userIDValue.(int64)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "хэрэглэгчийн буруу төрөлтэй байна"})
		return
	}
	booking, err := h.bookingService.GetByMyPackageID(c.Request.Context(), packageID, userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"booking": booking,
	})
}

func (h *BookingHandler) GetMyBookings(c *gin.Context) {
	userIDValue, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "хэрэглэгчийн мэдээлэл олдсонгүй"})
		return
	}
	userID, ok := userIDValue.(int64)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "хэрэглэгчийн буруу төрөлтэй байна"})
		return
	}
	bookings, err := h.bookingService.GetMyBookings(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	response.JSON(c, http.StatusOK, gin.H{
		"booking": bookings,
	})
}

func (h *BookingHandler) AllList(c *gin.Context){
	booking, err := h.bookingService.GetList(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"bookings": booking,
	})
}


func (h *BookingHandler) UpdatePayment(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Захиалгын ID буруу байна")
		return
	}
	userIDValue, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "хэрэглэгчийн мэдээлэл олдсонгүй"})
		return
	}

	userID, ok := userIDValue.(int64)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "хэрэглэгчийн буруу төрөлтэй байна"})
		return
	}
	booking, err := h.bookingService.UpdatePayment(c.Request.Context(), id, userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"message": "Амжилттай шинэчлэгдлээ",
		"booking": booking,
	})
}

func (h *BookingHandler) UpdateBookingStatus(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Захиалгын ID буруу байна")
		return
	}
	var req dto.UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	booking, err := h.bookingService.UpdateBookingStatus(c.Request.Context(), id, req.Status)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"message": "Амжилттай шинэчлэгдлээ",
		"booking": booking,
	})
}