package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type successResponse struct {
	Success bool  `json:"success"`
	Data    any   `json:"data"`
	Meta    *meta `json:"meta,omitempty"`
}

type meta struct {
	Page       uint `json:"page"`
	TotalPages uint `json:"total_pages"`
}

// OK responde 200 con los datos.
func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, successResponse{Success: true, Data: data})
}

// Created responde 201 con el recurso creado.
func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, successResponse{Success: true, Data: data})
}

// NoContent responde 204 sin cuerpo.
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// Paginated responde 200 con los datos y la información de la página.
func Paginated(c *gin.Context, data any, page, totalPages uint) {
	c.JSON(http.StatusOK, successResponse{
		Success: true,
		Data:    data,
		Meta:    &meta{Page: page, TotalPages: totalPages},
	})
}
