package delivery

import (
	"be-dummy/domains"
	"be-dummy/pkg/usecase"
	"context"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

type ParticipantsHandler struct {
	uc *usecase.ParticipantsUsecase
}

func NewParticipantsHandler(e *echo.Echo, uc *usecase.ParticipantsUsecase) {
	handler := &ParticipantsHandler{uc: uc}

	// Routes untuk CRUD Participants
	e.GET("/participants", handler.GetAllParticipants)
	e.GET("/participants/:id", handler.GetParticipantsByID)
	e.POST("/participants", handler.CreateParticipants)
	e.PUT("/participants/:id", handler.UpdateParticipants)
	e.DELETE("/participants/:id", handler.DeleteParticipants)

	// Routes untuk relasi
	e.GET("/user/:userId/participants", handler.GetParticipantsByUserID)
	e.GET("/Course/:CourseId/participants", handler.GetParticipantsByCourseID)
}

// GetAllParticipants retrieves all participants
func (h *ParticipantsHandler) GetAllParticipants(c echo.Context) error {
	ctx := context.Background()
	participants, err := h.uc.GetAllParticipants(ctx)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{
		"message": "Berhasil mengambil data participants",
		"data":    participants,
	})
}

// CreateParticipants creates a new participants enrollment
func (h *ParticipantsHandler) CreateParticipants(c echo.Context) error {
	var participants domains.Participants
	if err := c.Bind(&participants); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request body"})
	}
	
	ctx := context.Background()
	if err := h.uc.CreateParticipants(ctx, &participants); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	
	return c.JSON(http.StatusCreated, echo.Map{
		"message": "Participants berhasil didaftarkan ke Course",
		"data":    participants,
	})
}

// GetParticipantsByID retrieves a participants by ID
func (h *ParticipantsHandler) GetParticipantsByID(c echo.Context) error {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid participants ID"})
	}
	
	ctx := context.Background()
	participants, err := h.uc.GetParticipantsByID(ctx, uint(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "Participants tidak ditemukan"})
	}
	
	return c.JSON(http.StatusOK, echo.Map{
		"message": "Berhasil mengambil data participants",
		"data":    participants,
	})
}

// UpdateParticipants updates an existing participants
func (h *ParticipantsHandler) UpdateParticipants(c echo.Context) error {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid participants ID"})
	}
	
	var participants domains.Participants
	if err := c.Bind(&participants); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request body"})
	}

	participants.ID = uint(id)

	ctx := context.Background()
	if err := h.uc.UpdateParticipants(ctx, &participants); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	
	return c.JSON(http.StatusOK, echo.Map{
		"message": "Data participants berhasil diupdate",
		"data":    participants,
	})
}

// DeleteParticipants deletes a participants by ID
func (h *ParticipantsHandler) DeleteParticipants(c echo.Context) error {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid participants ID"})
	}
	
	ctx := context.Background()
	if err := h.uc.DeleteParticipants(ctx, uint(id)); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "Participants berhasil dihapus dari Course"})
}

// GetParticipantsByUserID retrieves participants by user ID
func (h *ParticipantsHandler) GetParticipantsByUserID(c echo.Context) error {
	userIdParam := c.Param("userId")
	userId, err := strconv.ParseUint(userIdParam, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid user ID"})
	}
	
	ctx := context.Background()
	participants, err := h.uc.GetParticipantsByUserID(ctx, uint(userId))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	
	return c.JSON(http.StatusOK, echo.Map{
		"message": "Berhasil mengambil data Course participants",
		"data":    participants,
	})
}

// GetParticipantsByCourseID retrieves participants by Course ID
func (h *ParticipantsHandler) GetParticipantsByCourseID(c echo.Context) error {
	CourseIdParam := c.Param("CourseId")
	CourseId, err := strconv.ParseUint(CourseIdParam, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid Course ID"})
	}
	
	ctx := context.Background()
	participants, err := h.uc.GetParticipantsByCourseID(ctx, uint(CourseId))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	
	return c.JSON(http.StatusOK, echo.Map{
		"message": "Berhasil mengambil daftar participants Course",
		"data":    participants,
	})
}
