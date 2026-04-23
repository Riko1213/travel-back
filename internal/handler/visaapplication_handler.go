package handler

import (
	"net/http"
	"strconv"

	"github.com/Riko1213/travel/internal/dto"
	"github.com/Riko1213/travel/internal/service"
	"github.com/Riko1213/travel/pkg/response"
	"github.com/gin-gonic/gin"
)

type VisaApplicationHandler struct {
	visaapplicationService *service.VisaApplicationService
}

func NewVisaApplicationHandler(visaapplicationService *service.VisaApplicationService) *VisaApplicationHandler {
	return &VisaApplicationHandler{visaapplicationService: visaapplicationService}
}

func (h *VisaApplicationHandler) Create(c *gin.Context) {
	var req dto.CreateVisaApplicationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	visaID, err := strconv.ParseInt(req.VisaID, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "алдаа гарлаа",
		})
		return
	}
	userID, err := strconv.ParseInt(req.UserID, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "алдаа гарлаа",
		})
		return
	}
	groupID, err := strconv.ParseInt(req.VisaGroupID, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "алдаа гарлаа",
		})
		return
	}
	application, err := h.visaapplicationService.Create(c.Request.Context(), visaID, userID, groupID, &req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusCreated, gin.H{
		"message": "Амжилттай бүртгэгдлээ",
		"application": application,
	})
}
func (h *VisaApplicationHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	application, err := h.visaapplicationService.GetByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"application": application,
	})
}

func (h *VisaApplicationHandler) GetList(c *gin.Context) {
	applications, err := h.visaapplicationService.GetList(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"applications": applications,
	})
}
func (h *VisaApplicationHandler) GetMyApplications(c *gin.Context) {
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
	applications, err := h.visaapplicationService.GetByUserID(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"applications": applications,
	})
}

func (h *VisaApplicationHandler) UpdateStatus(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	var req dto.UpdateVisaApplicationStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	application, err := h.visaapplicationService.UpdateStatus(c.Request.Context(), id, req.Status)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"message": "Амжилттай шинэчлэгдлээ",
		"application" : application,
	})
}

func (h *VisaApplicationHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	err = h.visaapplicationService.Delete(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"message": "Амжилттай устгагдлаа",
	})
}