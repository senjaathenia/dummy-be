package delivery

import (
	"be-dummy/domains"
	"be-dummy/pkg/usecase"
	"context"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

type UserHandler struct {
	uc *usecase.UserUsecase
}

func NewUserHandler(e *echo.Echo, uc *usecase.UserUsecase) {
	handler := &UserHandler{uc: uc}
	e.GET("/users", handler.GetUsers)
	e.GET("/users/:id", handler.GetUserByID)
	e.POST("/users", handler.CreateUser)
	e.PUT("/users/:id", handler.UpdateUser)
	e.DELETE("/users/:id", handler.DeleteUser)
}

func (h *UserHandler) GetUsers(c echo.Context) error {
	ctx := context.Background()
	users, err := h.uc.GetAllUsers(ctx)
	if err != nil {
		response := domains.Response{
			Message: "Gagal mengambil data users",
			Data:    nil,
			Errors:  []domains.ErrorDetail{{Message: err.Error(), Parameter: "general"}},
			Code:    http.StatusInternalServerError,
		}
		return c.JSON(http.StatusInternalServerError, response)
	}
	
	response := domains.Response{
		Message: "Berhasil mengambil data users",
		Data:    users,
		Errors:  []domains.ErrorDetail{},
		Code:    http.StatusOK,
	}
	return c.JSON(http.StatusOK, response)
}

func (h *UserHandler) CreateUser(c echo.Context) error {
	var user domains.User
	if err := c.Bind(&user); err != nil {
		response := domains.Response{
			Message: "Invalid request body",
			Data:    nil,
			Errors:  []domains.ErrorDetail{{Message: err.Error(), Parameter: "body"}},
			Code:    http.StatusBadRequest,
		}
		return c.JSON(http.StatusBadRequest, response)
	}
	
	ctx := context.Background()
	if err := h.uc.CreateUser(ctx, &user); err != nil {
		response := domains.Response{
			Message: "Gagal membuat user",
			Data:    nil,
			Errors:  []domains.ErrorDetail{{Message: err.Error(), Parameter: "general"}},
			Code:    http.StatusInternalServerError,
		}
		return c.JSON(http.StatusInternalServerError, response)
	}
	
	response := domains.Response{
		Message: "User berhasil dibuat",
		Data:    user,
		Errors:  []domains.ErrorDetail{},
		Code:    http.StatusCreated,
	}
	return c.JSON(http.StatusCreated, response)
}

// GetUserByID retrieves a single user by ID
func (h *UserHandler) GetUserByID(c echo.Context) error {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		response := domains.Response{
			Message: "Invalid user ID",
			Data:    nil,
			Errors:  []domains.ErrorDetail{{Message: "ID harus berupa angka", Parameter: "id"}},
			Code:    http.StatusBadRequest,
		}
		return c.JSON(http.StatusBadRequest, response)
	}
	
	ctx := context.Background()
	user, err := h.uc.GetUserByID(ctx, uint(id))
	if err != nil {
		response := domains.Response{
			Message: "User tidak ditemukan",
			Data:    nil,
			Errors:  []domains.ErrorDetail{{Message: err.Error(), Parameter: "id"}},
			Code:    http.StatusNotFound,
		}
		return c.JSON(http.StatusNotFound, response)
	}
	
	response := domains.Response{
		Message: "Berhasil mengambil data user",
		Data:    user,
		Errors:  []domains.ErrorDetail{},
		Code:    http.StatusOK,
	}
	return c.JSON(http.StatusOK, response)
}

// UpdateUser updates an existing user
func (h *UserHandler) UpdateUser(c echo.Context) error {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		response := domains.Response{
			Message: "Invalid user ID",
			Data:    nil,
			Errors:  []domains.ErrorDetail{{Message: "ID harus berupa angka", Parameter: "id"}},
			Code:    http.StatusBadRequest,
		}
		return c.JSON(http.StatusBadRequest, response)
	}
	
	var user domains.User
	if err := c.Bind(&user); err != nil {
		response := domains.Response{
			Message: "Invalid request body",
			Data:    nil,
			Errors:  []domains.ErrorDetail{{Message: err.Error(), Parameter: "body"}},
			Code:    http.StatusBadRequest,
		}
		return c.JSON(http.StatusBadRequest, response)
	}
	
	// Set the ID from URL parameter
	user.ID = uint(id)
	
	ctx := context.Background()
	if err := h.uc.UpdateUser(ctx, &user); err != nil {
		response := domains.Response{
			Message: "Gagal mengupdate user",
			Data:    nil,
			Errors:  []domains.ErrorDetail{{Message: err.Error(), Parameter: "general"}},
			Code:    http.StatusInternalServerError,
		}
		return c.JSON(http.StatusInternalServerError, response)
	}
	
	response := domains.Response{
		Message: "User berhasil diupdate",
		Data:    user,
		Errors:  []domains.ErrorDetail{},
		Code:    http.StatusOK,
	}
	return c.JSON(http.StatusOK, response)
}

// DeleteUser deletes a user by ID
func (h *UserHandler) DeleteUser(c echo.Context) error {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		response := domains.Response{
			Message: "Invalid user ID",
			Data:    nil,
			Errors:  []domains.ErrorDetail{{Message: "ID harus berupa angka", Parameter: "id"}},
			Code:    http.StatusBadRequest,
		}
		return c.JSON(http.StatusBadRequest, response)
	}
	
	ctx := context.Background()
	if err := h.uc.DeleteUser(ctx, uint(id)); err != nil {
		response := domains.Response{
			Message: "Gagal menghapus user",
			Data:    nil,
			Errors:  []domains.ErrorDetail{{Message: err.Error(), Parameter: "general"}},
			Code:    http.StatusInternalServerError,
		}
		return c.JSON(http.StatusInternalServerError, response)
	}
	
	response := domains.Response{
		Message: "User berhasil dihapus",
		Data:    nil,
		Errors:  []domains.ErrorDetail{},
		Code:    http.StatusOK,
	}
	return c.JSON(http.StatusOK, response)
}
