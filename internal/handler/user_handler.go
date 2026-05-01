package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/Riko1213/travel/internal/dto"
	auth "github.com/Riko1213/travel/internal/helper"
	"github.com/Riko1213/travel/internal/service"
	"github.com/Riko1213/travel/pkg/response"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) GetUsers(c *gin.Context) {
	users, err := h.userService.GetAll(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.JSON(c, http.StatusOK, users)
}

func (h *UserHandler) GetUserByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "хэрэглэгчийн ID буруу байна")
		return
	}

	user, documents, err := h.userService.GetByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusNotFound, "хэрэглэгч олдсонгүй")
		return
	}

	response.JSON(c, http.StatusOK, gin.H{
		"user":      user,
		"documents": documents,
	})
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "хэрэглэгчийн ID буруу байна")
		return
	}
	if !auth.CanUpdateUser(c, id) {
		response.Error(c, http.StatusForbidden, "хэрэглэгчийн мэдээллийг өөрчлөх боломжгүй")
		return
	}

	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.userService.Update(c.Request.Context(), id, req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.JSON(c, http.StatusOK, gin.H{
		"message": "хэрэглэгч амжилттай шинэчлэгдлээ",
		"user":    user,
	})
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "хэрэглэгчийн ID буруу байна")
		return
	}

	if err := h.userService.Delete(c.Request.Context(), id); err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}

	response.JSON(c, http.StatusOK, gin.H{
		"message": "хэрэглэгч амжилттай устгагдлаа",
	})
}

func (h *UserHandler) UploadImage(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "хэрэглэгчийн ID буруу байна")
		return
	}

	fileHeader, err := c.FormFile("image")
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Зураг файл олдсонгүй")
		return
	}

	user, err := h.userService.UploadImage(c.Request.Context(), id, fileHeader)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.JSON(c, http.StatusOK, gin.H{
		"message": "Зураг амжилттай upload хийгдлээ",
		"user": user,
	})
}

func (h *UserHandler) DeleteImage(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "хэрэглэгчийн ID буруу байна")
		return
	}
	user, err := h.userService.DeleteImage(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"message": "Зураг амжилттай устгагдлаа",
		"user": user,
	})
}

func (h *UserHandler) UploadDocument(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "хэрэглэгчийн ID буруу байна")
		return
	}
	fileHeader, err := c.FormFile("file")
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Баримт файл олдсонгүй")
		return
	}
	document, err := h.userService.UploadDocument(c.Request.Context(), id, fileHeader)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"message": "Баримт амжилттай upload хийгдлээ",
		"document": document,
	})
}

func (s *UserHandler) DeleteDocument(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Баримтын ID буруу байна")
		return
	}
	doc_id, err := strconv.ParseInt(c.Param("doc_id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Баримтын ID буруу байна")
		return
	}
	err = s.userService.DeleteDocument(c.Request.Context(), id, doc_id)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{
		"message": "Баримт амжилттай устгагдлаа",
	})
}