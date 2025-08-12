package delivery

import (
	"be-dummy/domains"
	"be-dummy/pkg/usecase"
	"context"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

type CourseHandler struct {
	uc *usecase.CourseUsecase
}

func NewCourseHandler(e *echo.Echo, uc *usecase.CourseUsecase) {
	handler := &CourseHandler{uc: uc}
	
	// Routes untuk CRUD course
	e.GET("/course", handler.GetAllCourse)
	e.GET("/course/:id", handler.GetCourseByID)
	e.POST("/course", handler.CreateCourse)
	e.PUT("/course/:id", handler.UpdateCourse)
	e.DELETE("/course/:id", handler.DeleteCourse)
	
	// Route untuk mendapatkan course berdasarkan mentor
	e.GET("/mentor/:mentorId/course", handler.GetCourseByMentorID)
}

// GetAllCourse retrieves all courses
func (h *CourseHandler) GetAllCourse(c echo.Context) error {
	ctx := context.Background()
	course, err := h.uc.GetAllCourse(ctx)
	if err != nil {
		response := domains.Response{
			Message: "Gagal mengambil data course",
			Data:    nil,
			Errors:  []domains.ErrorDetail{{Message: err.Error(), Parameter: "general"}},
			Code:    http.StatusInternalServerError,
		}
		return c.JSON(http.StatusInternalServerError, response)
	}
	
	response := domains.Response{
		Message: "Berhasil mengambil data course",
		Data:    course,
		Errors:  []domains.ErrorDetail{},
		Code:    http.StatusOK,
	}
	return c.JSON(http.StatusOK, response)
}

// CreateCourse creates a new course
func (h *CourseHandler) CreateCourse(c echo.Context) error {
	var course domains.Course
	if err := c.Bind(&course); err != nil {
		response := domains.Response{
			Message: "Invalid request body",
			Data:    nil,
			Errors:  []domains.ErrorDetail{{Message: err.Error(), Parameter: "body"}},
			Code:    http.StatusBadRequest,
		}
		return c.JSON(http.StatusBadRequest, response)
	}
	
	ctx := context.Background()
	if err := h.uc.CreateCourse(ctx, &course); err != nil {
		response := domains.Response{
			Message: "Gagal membuat course",
			Data:    nil,
			Errors:  []domains.ErrorDetail{{Message: err.Error(), Parameter: "general"}},
			Code:    http.StatusInternalServerError,
		}
		return c.JSON(http.StatusInternalServerError, response)
	}
	
	response := domains.Response{
		Message: "Course berhasil dibuat",
		Data:    course,
		Errors:  []domains.ErrorDetail{},
		Code:    http.StatusCreated,
	}
	return c.JSON(http.StatusCreated, response)
}

// GetCourseByID retrieves a course by ID
func (h *CourseHandler) GetCourseByID(c echo.Context) error {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid course ID"})
	}
	
	ctx := context.Background()
	course, err := h.uc.GetCourseByID(ctx, uint(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "Course tidak ditemukan"})
	}
	
	return c.JSON(http.StatusOK, echo.Map{
		"message": "Berhasil mengambil data course",
		"data":    course,
	})
}

// UpdateCourse updates an existing course
func (h *CourseHandler) UpdateCourse(c echo.Context) error {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid course ID"})
	}
	
	var course domains.Course
	if err := c.Bind(&course); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request body"})
	}

	course.ID = uint(id)

	ctx := context.Background()
	if err := h.uc.UpdateCourse(ctx, &course); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	
	return c.JSON(http.StatusOK, echo.Map{
		"message": "Course berhasil diupdate",
		"data":    course,
	})
}

// DeleteCourse deletes a course by ID
func (h *CourseHandler) DeleteCourse(c echo.Context) error {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid course ID"})
	}
	
	ctx := context.Background()
	if err := h.uc.DeleteCourse(ctx, uint(id)); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "Course berhasil dihapus"})
}

// GetCourseByMentorID retrieves courses by mentor ID
func (h *CourseHandler) GetCourseByMentorID(c echo.Context) error {
	mentorIdParam := c.Param("mentorId")
	mentorId, err := strconv.ParseUint(mentorIdParam, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid mentor ID"})
	}
	
	ctx := context.Background()
	course, err := h.uc.GetCourseByMentorID(ctx, uint(mentorId))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	
	return c.JSON(http.StatusOK, echo.Map{
		"message": "Berhasil mengambil data course mentor",
		"data":    course,
	})
}
