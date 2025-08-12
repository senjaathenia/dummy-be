package delivery

import (
	"be-dummy/domains"
	"be-dummy/pkg/usecase"
	"context"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

type AssignmentHandler struct {
	uc *usecase.AssignmentUsecase
}

func NewAssignmentHandler(e *echo.Echo, uc *usecase.AssignmentUsecase) {
	handler := &AssignmentHandler{uc: uc}

	// Routes untuk CRUD Assignment
	e.GET("/assignment", handler.GetAllAssignment)
	e.GET("/assignment/:id", handler.GetAssignmentByID)
	e.POST("/assignment", handler.CreateAssignment)
	e.PUT("/assignment/:id", handler.UpdateAssignment)
	e.DELETE("/assignment/:id", handler.DeleteAssignment)

	// Routes untuk relasi dan fitur khusus
	e.GET("/Course/:CourseId/assignment", handler.GetAssignmentBySessionID)
	e.GET("/peserta/:pesertaId/assignment", handler.GetAssignmentByParticipantID)
	e.PUT("/assignment/:id/nilai", handler.UpdateScoreAssignment)
}

// GetAllAssignment retrieves all assignment
func (h *AssignmentHandler) GetAllAssignment(c echo.Context) error {
	ctx := context.Background()
	assignments, err := h.uc.GetAllAssignments(ctx)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{
		"message": "Berhasil mengambil data assignment",
		"data":    assignments,
	})
}

// CreateAssignment creates a new assignment submission
func (h *AssignmentHandler) CreateAssignment(c echo.Context) error {
	var assignment domains.Assignment
	if err := c.Bind(&assignment); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request body"})
	}
	
	ctx := context.Background()
	if err := h.uc.CreateAssignment(ctx, &assignment); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	
	return c.JSON(http.StatusCreated, echo.Map{
		"message": "Assignment berhasil dibuat",
		"data":    assignment,
	})
}

// GetAssignmentByID retrieves an assignment by ID
func (h *AssignmentHandler) GetAssignmentByID(c echo.Context) error {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid assignment ID"})
	}
	
	ctx := context.Background()
	assignment, err := h.uc.GetAssignmentByID(ctx, uint(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "Assignment tidak ditemukan"})
	}
	
	return c.JSON(http.StatusOK, echo.Map{
		"message": "Berhasil mengambil data assignment",
		"data":    assignment,
	})
}

// UpdateAssignment updates an existing assignment (used for uploading file)
func (h *AssignmentHandler) UpdateAssignment(c echo.Context) error {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid assignment ID"})
	}
	
	var assignment domains.Assignment
	if err := c.Bind(&assignment); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request body"})
	}

	assignment.ID = uint(id)

	ctx := context.Background()
	if err := h.uc.UpdateAssignment(ctx, &assignment); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	
	return c.JSON(http.StatusOK, echo.Map{
		"message": "Assignment berhasil diupdate",
		"data":    assignment,
	})
}

// DeleteAssignment deletes an assignment by ID
func (h *AssignmentHandler) DeleteAssignment(c echo.Context) error {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid assignment ID"})
	}
	
	ctx := context.Background()
	if err := h.uc.DeleteAssignment(ctx, uint(id)); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "Assignment berhasil dihapus"})
}

// GetAssignmentBySessionID retrieves assignment by session ID
func (h *AssignmentHandler) GetAssignmentBySessionID(c echo.Context) error {
	sessionIDParam := c.Param("sessionId")
	sessionId, err := strconv.ParseUint(sessionIDParam, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid session ID"})
	}
	
	ctx := context.Background()
	assignment, err := h.uc.GetAssignmentByCourseID(ctx, uint(sessionId))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	
	return c.JSON(http.StatusOK, echo.Map{
		"message": "Berhasil mengambil data assignment Course",
		"data":    assignment,
	})
}

// GetAssignmentByParticipantID retrieves assignment by participant ID
func (h *AssignmentHandler) GetAssignmentByParticipantID(c echo.Context) error {
	participantIDParam := c.Param("participantId")
	participantId, err := strconv.ParseUint(participantIDParam, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid participant ID"})
	}
	
	ctx := context.Background()
	assignment, err := h.uc.GetAssignmentByPesertaID(ctx, uint(participantId))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	
	return c.JSON(http.StatusOK, echo.Map{
		"message": "Berhasil mengambil data assignment peserta",
		"data":    assignment,
	})
}

// UpdateScoreAssignment updates the score of a assignment
func (h *AssignmentHandler) UpdateScoreAssignment(c echo.Context) error {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid assignment ID"})
	}
	
	var request struct {
		Score float64 `json:"score" validate:"required,min=0,max=100"`
	}
	
	if err := c.Bind(&request); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request body"})
	}
	
	ctx := context.Background()
	if err := h.uc.UpdateScore(ctx, uint(id), request.Score); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	
	return c.JSON(http.StatusOK, echo.Map{
		"message": "Score assignment berhasil diupdate",
		"score":   request.Score,
	})
}
