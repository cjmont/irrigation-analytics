// Package controller - Capa de presentación HTTP
// Maneja requests y responses HTTP
package controller

import (
	"errors"
	"net/http"
	"strconv"
	"time"
	"strings"

	"irrigation-analytics/internal/model"
	"irrigation-analytics/internal/service"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// IrrigationController - Controlador para endpoints de riego
type IrrigationController struct {
	service service.IrrigationService
	logger  *zap.Logger
}

// NewIrrigationController - Constructor del controlador
func NewIrrigationController(svc service.IrrigationService, logger *zap.Logger) *IrrigationController {
	return &IrrigationController{
		service: svc,
		logger:  logger,
	}
}

// GetIrrigationAnalytics - Handler para GET /v1/farms/:farm_id/irrigation/analytics
// @Summary      Get irrigation analytics
// @Description  Returns irrigation analytics with year-over-year comparisons
// @Tags         irrigation
// @Produce      json
// @Param        farm_id     path      int     true   "Farm ID"
// @Param        start_date  query     string  false  "Start date (ISO 8601)"
// @Param        end_date    query     string  false  "End date (ISO 8601)"
// @Param        sector_id   query     int     false  "Sector ID filter"
// @Param        aggregation query     string  false  "Aggregation: daily, weekly, monthly"
// @Success      200         {object}  model.AnalyticsResponse
// @Failure      400         {object}  model.ErrorResponse
// @Failure      404         {object}  model.ErrorResponse
// @Failure      500         {object}  model.ErrorResponse
// @Router       /v1/farms/{farm_id}/irrigation/analytics [get]
func (c *IrrigationController) GetIrrigationAnalytics(ctx *gin.Context) {
	// 1. Parseamos farm_id del path
	farmIDStr := ctx.Param("farm_id")
	farmID, err := strconv.ParseUint(farmIDStr, 10, 32)
	if err != nil {
		c.logger.Warn("invalid farm_id", zap.String("farm_id", farmIDStr))
		ctx.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error: "invalid farm_id: must be a positive integer",
			Code:  "INVALID_FARM_ID",
		})
		return
	}

	// 2. Construimos request
	req := &model.AnalyticsRequest{
		FarmID: uint(farmID),
	}

	// Parseamos start_date
	if startDateStr := ctx.Query("start_date"); startDateStr != "" {
		startDate, err := time.Parse(time.RFC3339, startDateStr)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, model.ErrorResponse{
				Error: "invalid start_date format: use ISO 8601",
				Code:  "INVALID_DATE_FORMAT",
			})
			return
		}
		req.StartDate = &startDate
	}

	// Parseamos end_date
	if endDateStr := ctx.Query("end_date"); endDateStr != "" {
		endDate, err := time.Parse(time.RFC3339, endDateStr)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, model.ErrorResponse{
				Error: "invalid end_date format: use ISO 8601",
				Code:  "INVALID_DATE_FORMAT",
			})
			return
		}
		req.EndDate = &endDate
	}

	// Parseamos sector_id
	if sectorIDStr := ctx.Query("sector_id"); sectorIDStr != "" {
		sectorID, err := strconv.ParseUint(sectorIDStr, 10, 32)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, model.ErrorResponse{
				Error: "invalid sector_id: must be a positive integer",
				Code:  "INVALID_SECTOR_ID",
			})
			return
		}
		sectorIDUint := uint(sectorID)
		req.SectorID = &sectorIDUint
	}

	// Parseamos aggregation
	aggregation := ctx.Query("aggregation")
	if aggregation != "" {
		if aggregation != "daily" && aggregation != "weekly" && aggregation != "monthly" {
			ctx.JSON(http.StatusBadRequest, model.ErrorResponse{
				Error: "invalid aggregation: must be daily, weekly, or monthly",
				Code:  "INVALID_AGGREGATION",
			})
			return
		}
		req.Aggregation = aggregation
	}

	// 3. Llamamos al servicio
	response, err := c.service.GetIrrigationAnalytics(ctx.Request.Context(), req)
	if err != nil {
		c.handleError(ctx, err)
		return
	}

	// 4. Retornamos respuesta
	ctx.JSON(http.StatusOK, response)
}

// handleError - Mapea errores a códigos HTTP
func (c *IrrigationController) handleError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrFarmNotFound):
		ctx.JSON(http.StatusNotFound, model.ErrorResponse{
			Error: "farm not found",
			Code:  "FARM_NOT_FOUND",
		})
	case errors.Is(err, service.ErrInvalidDateRange):
		ctx.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error: err.Error(),
			Code:  "INVALID_DATE_RANGE",
		})
	default:
		c.logger.Error("internal error", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, model.ErrorResponse{
			Error: "internal server error",
			Code:  "INTERNAL_ERROR",
		})
	}
}

// POST
// CreateIrrigationData - POST /v1/farms/:farm_id/irrigation
func (c *IrrigationController) CreateIrrigationData(ctx *gin.Context) {
    // 1. Parsear farm_id del path
    farmIDStr := ctx.Param("farm_id")
    farmID, err := strconv.ParseUint(farmIDStr, 10, 32)
    if err != nil {
        ctx.JSON(http.StatusBadRequest, model.ErrorResponse{
            Error: "invalid farm_id: must be a positive integer",
            Code:  "INVALID_FARM_ID",
        })
        return
    }

    // 2. Parsear body JSON
    var req model.CreateIrrigationRequest
    if err := ctx.ShouldBindJSON(&req); err != nil {
        ctx.JSON(http.StatusBadRequest, model.ErrorResponse{
            Error:   "invalid request body",
            Code:    "INVALID_REQUEST_BODY",
            Details: map[string]interface{}{"validation_error": err.Error()},
        })
        return
    }

    // 3. Llamar al service
    response, err := c.service.CreateIrrigationData(ctx.Request.Context(), uint(farmID), &req)
    if err != nil {
        c.handleCreateError(ctx, err)
        return
    }

    // 4. Retornar respuesta exitosa
    ctx.JSON(http.StatusCreated, response)
}

// handleCreateError - Maneja errores del POST
func (c *IrrigationController) handleCreateError(ctx *gin.Context, err error) {
    switch {
    case errors.Is(err, service.ErrFarmNotFound):
        ctx.JSON(http.StatusNotFound, model.ErrorResponse{
            Error: "farm not found",
            Code:  "FARM_NOT_FOUND",
        })
    case errors.Is(err, service.ErrSectorNotFound):
        ctx.JSON(http.StatusNotFound, model.ErrorResponse{
            Error: "sector not found",
            Code:  "SECTOR_NOT_FOUND",
        })
    case errors.Is(err, service.ErrSectorNotInFarm):
        ctx.JSON(http.StatusBadRequest, model.ErrorResponse{
            Error: "sector does not belong to this farm",
            Code:  "SECTOR_NOT_IN_FARM",
        })
    case errors.Is(err, service.ErrInvalidTimeRange):
        ctx.JSON(http.StatusBadRequest, model.ErrorResponse{
            Error: "end_time must be after start_time",
            Code:  "INVALID_TIME_RANGE",
        })
    default:
        // Verificar si es error de formato de fecha
        if strings.Contains(err.Error(), "invalid") && strings.Contains(err.Error(), "time") {
            ctx.JSON(http.StatusBadRequest, model.ErrorResponse{
                Error: err.Error(),
                Code:  "INVALID_DATE_FORMAT",
            })
            return
        }
        c.logger.Error("internal error", zap.Error(err))
        ctx.JSON(http.StatusInternalServerError, model.ErrorResponse{
            Error: "internal server error",
            Code:  "INTERNAL_ERROR",
        })
    }
}

// HealthCheck - GET /health
func (c *IrrigationController) HealthCheck(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}
