package delivery

import (
	"be-dummy/domains"
	"be-dummy/pkg/usecase"
	"context"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

type SessionHandler struct {
	uc *usecase.SessionUsecase
}

func NewSessionHandler(e *echo.Echo, uc *usecase.SessionUsecase) {
	handler := &SessionHandler{uc: uc}

	// Routes untuk CRUD Session
	e.GET("/session", handler.GetAllSession)
	e.GET("/session/:id", handler.GetSessionByID)
	e.POST("/session", handler.CreateSession)
	e.PUT("/session/:id", handler.UpdateSession)
	e.DELETE("/session/:id", handler.DeleteSession)

	// Route untuk mendapatkan session berdasarkan Course
	e.GET("/Course/:CourseId/session", handler.GetSessionByCourseID)
}

// GetAllSession retrieves all session
func (h *SessionHandler) GetAllSession(c echo.Context) error {
	ctx := context.Background()
	session, err := h.uc.GetAllSession(ctx)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{
		"message": "Berhasil mengambil data session",
		"data":    session,
	})
}

// CreateSession creates a new session
func (h *SessionHandler) CreateSession(c echo.Context) error {
	var session domains.Session
	if err := c.Bind(&session); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request body"})
	}
	
	ctx := context.Background()
	if err := h.uc.CreateSession(ctx, &session); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	
	return c.JSON(http.StatusCreated, echo.Map{
		"message": "Session berhasil dibuat",
		"data":    session,
	})
}

// GetSessionByID retrieves a session by ID
func (h *SessionHandler) GetSessionByID(c echo.Context) error {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid session ID"})
	}
	
	ctx := context.Background()
	session, err := h.uc.GetSessionByID(ctx, uint(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "Session tidak ditemukan"})
	}
	
	return c.JSON(http.StatusOK, echo.Map{
		"message": "Berhasil mengambil data session",
		"data":    session,
	})
}

// Session updates an existing session
func (h *SessionHandler) UpdateSession(c echo.Context) error {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid session ID"})
	}
	
	var session domains.Session
	if err := c.Bind(&session); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request body"})
	}

	session.ID = uint(id)

	ctx := context.Background()
	if err := h.uc.UpdateSession(ctx, &session); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	
	return c.JSON(http.StatusOK, echo.Map{
		"message": "Session berhasil diupdate",
		"data":    session,
	})
}

// DeleteSession deletes a session by ID
func (h *SessionHandler) DeleteSession(c echo.Context) error {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid session ID"})
	}
	
	ctx := context.Background()
	if err := h.uc.DeleteSession(ctx, uint(id)); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "Session berhasil dihapus"})
}

// GetSessionByCourseID retrieves session by Course ID
func (h *SessionHandler) GetSessionByCourseID(c echo.Context) error {
	CourseIdParam := c.Param("CourseId")
	CourseId, err := strconv.ParseUint(CourseIdParam, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid Course ID"})
	}
	
	ctx := context.Background()
	session, err := h.uc.GetSessionByCourseID(ctx, uint(CourseId))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	
	return c.JSON(http.StatusOK, echo.Map{
		"message": "Berhasil mengambil data session Course",
		"data":    session,
	})
}
