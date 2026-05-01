package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/Riko1213/travel/internal/dto"
	"github.com/Riko1213/travel/internal/service"
	"github.com/Riko1213/travel/pkg/response"
)

type VisaHandler struct {
	visaService *service.VisaService
}

func NewVisaHandler(visaService *service.VisaService) *VisaHandler {
	return &VisaHandler{visaService: visaService}
}

func (h *VisaHandler) Create(c *gin.Context) {
	var req dto.CreateVisaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	visa, err := h.visaService.Create(c.Request.Context(), &req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusCreated, gin.H{
		"message": "Амжилттай бүртгэгдлээ",
		"visa": visa,
	})
}

func (h *VisaHandler) GetList(c *gin.Context) {
	visas, err := h.visaService.GetList(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"visas": visas,
	})
}

func (h *VisaHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Визний ID буруу байна")
		return
	}
	visa,groups, err := h.visaService.GetByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"visa": visa,
		"groups": groups,
	})
}

func (h *VisaHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Визний ID буруу байна")
		return
	}
	var req dto.UpdateVisaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	visa, err := h.visaService.Update(c.Request.Context(), id, &req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"message": "Амжилттай шинэчлэгдлээ",
		"visa":    visa,
	})
}

func (h *VisaHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Визний ID буруу байна")
		return
	}
	err = h.visaService.Delete(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"message": "Виз амжилттай устгагдлаа",
	})
}

func (h *VisaHandler) UploadImage(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Визний ID буруу байна")
		return
	}

	fileHeader, err := c.FormFile("image")
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Зураг файл олдсонгүй")
		return
	}

	visa, err := h.visaService.UploadImage(c.Request.Context(), id, fileHeader)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.JSON(c, http.StatusOK, gin.H{
		"message": "Зураг амжилттай upload хийгдлээ",
		"visa": visa,
	})
}

func (h *VisaHandler) DeleteImage(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Визний ID буруу байна")
		return
	}
	visa, err := h.visaService.DeleteImage(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"message": "Зураг амжилттай устгагдлаа",
		"visa": visa,
	})
}