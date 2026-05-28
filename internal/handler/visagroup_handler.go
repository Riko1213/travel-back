package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/Riko1213/travel/internal/dto"
	"github.com/Riko1213/travel/internal/service"
	"github.com/Riko1213/travel/pkg/response"
)

type VisaGroupHandler struct {
	visagroupService *service.VisaGroupService
}

func NewVisaGroupHandler(visagroupService *service.VisaGroupService) *VisaGroupHandler {
	return &VisaGroupHandler{visagroupService: visagroupService}
}

func (h *VisaGroupHandler) Create(c *gin.Context) {
	var req dto.CreateVisaGroupRequest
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

	vgroup, err := h.visagroupService.Create(c.Request.Context(), visaID, &req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusCreated, gin.H{
		"message": "Амжилттай бүртгэгдлээ",
		"group":   vgroup,
	})
}

func (h *VisaGroupHandler) GetList(c *gin.Context) {
	vgroups, err := h.visagroupService.GetList(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"groups": vgroups,
	})
}

func (h *VisaGroupHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Визний ID буруу байна")
		return
	}
	var req dto.UpdateVisaGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	group, err := h.visagroupService.Update(c.Request.Context(), id, &req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"message": "Амжилттай шинэчлэгдлээ",
		"group":   group,
	})
}

func (h *VisaGroupHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Визний ID буруу байна")
		return
	}
	if err := h.visagroupService.Delete(c.Request.Context(), id); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"message": "Амжилттай устгагдлаа",
	})
}
