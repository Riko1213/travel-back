package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/Riko1213/travel/internal/dto"
	"github.com/Riko1213/travel/internal/service"
	"github.com/Riko1213/travel/pkg/response"
)

type PackageHandler struct {
	packageService *service.PackageService
}

func NewPackageHandler(packageService *service.PackageService) *PackageHandler {
	return &PackageHandler{packageService: packageService}
}

func (h *PackageHandler) Create(c *gin.Context) {
	var req dto.CreatePackageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	pkg, err := h.packageService.Create(c.Request.Context(), &req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusCreated, gin.H{
		"message": "Амжилттай бүртгэгдлээ",
		"package":    pkg,
	})
}

func (h *PackageHandler) GetList(c *gin.Context) {
	packages, err := h.packageService.GetList(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"packages": packages,
	})
}

func (h *PackageHandler) GetListForAdmin(c *gin.Context) {
	packages, err := h.packageService.GetListForAdmin(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"packages": packages,
	})
}

func (h *PackageHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Аялалын ID буруу байна")
		return
	}
	pkg, err := h.packageService.GetByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"package": pkg,
	})
}

func (h *PackageHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Аялалын ID буруу байна")
		return
	}
	var req dto.UpdatePackageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	pkg, err := h.packageService.Update(c.Request.Context(), id, &req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"message": "Амжилттай шинэчлэгдлээ",
		"package":    pkg,
	})
}

func (h *PackageHandler) UpdateActive(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Аялалын ID буруу байна")
		return
	}
	var req dto.UpdatePackageActiveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if req.Active == nil {
		response.Error(c, http.StatusBadRequest, "active is required")
		return
	}
	pkg, err := h.packageService.UpdateActive(c.Request.Context(), id, *req.Active)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"message": "Амжилттай шинэчлэгдлээ",
		"package":    pkg,
	})
}

func (h *PackageHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Аялалын ID буруу байна")
		return
	}
	err = h.packageService.Delete(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"message": "Аялал амжилттай устгагдлаа",
	})
}

func (h *PackageHandler) UploadImage(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Аялалын ID буруу байна")
		return
	}

	fileHeader, err := c.FormFile("image")
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Зураг файл олдсонгүй")
		return
	}

	pkg, err := h.packageService.UploadImage(c.Request.Context(), id, fileHeader)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.JSON(c, http.StatusOK, gin.H{
		"message": "Зураг амжилттай upload хийгдлээ",
		"package": pkg,
	})
}

func (h *PackageHandler) DeleteImage(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Аялалын ID буруу байна")
		return
	}
	pkg, err := h.packageService.DeleteImage(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"message": "Зураг амжилттай устгагдлаа",
		"package": pkg,
	})
}

func (h *PackageHandler) CreateHistory(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Аялалын ID буруу байна")
		return
	}
	var req dto.CreatePackageHistoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	history, err := h.packageService.CreateHistory(c.Request.Context(), id, &req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusCreated, gin.H{
		"message": "Амжилттай бүртгэгдлээ",
		"history": history,
	})
}

func (h *PackageHandler) GetHistories(c *gin.Context) {
	histories, err := h.packageService.GetHistories(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"histories": histories,
	})
}

func (h *PackageHandler) UpdateHistory(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Аялалын ID буруу байна")
		return
	}
	var req dto.UpdatePackageHistoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	history, err := h.packageService.UpdateHistory(c.Request.Context(), uint(id), &req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"message": "Амжилттай шинэчлэгдлээ",
		"history": history,
	})
}

func (h *PackageHandler) DeleteHistory(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Аялалын ID буруу байна")
		return
	}
	err = h.packageService.DeleteHistory(c.Request.Context(), uint(id))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"message": "Амжилттай устгагдлаа",
	})
}