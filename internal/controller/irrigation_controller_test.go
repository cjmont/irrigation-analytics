// Package controller - Tests de integración para el controller
package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"irrigation-analytics/internal/model"
	"irrigation-analytics/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

// MockService - Mock del servicio para tests
type MockService struct {
	mock.Mock
}

// GetIrrigationAnalytics - Mock del método de analytics
func (m *MockService) GetIrrigationAnalytics(ctx context.Context, req *model.AnalyticsRequest) (*model.AnalyticsResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.AnalyticsResponse), args.Error(1)
}

// setupTestRouter - Configura router para tests
func setupTestRouter(ctrl *IrrigationController) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/health", ctrl.HealthCheck)
	router.GET("/v1/farms/:farm_id/irrigation/analytics", ctrl.GetIrrigationAnalytics)
	return router
}

// TestHealthCheck - Test del endpoint de health
func TestHealthCheck(t *testing.T) {
	logger := zap.NewNop()
	mockService := new(MockService)
	ctrl := NewIrrigationController(mockService, logger)
	router := setupTestRouter(ctrl)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]string
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, "healthy", response["status"])
}

// TestGetIrrigationAnalytics_Success - Test happy path
func TestGetIrrigationAnalytics_Success(t *testing.T) {
	logger := zap.NewNop()
	mockService := new(MockService)
	ctrl := NewIrrigationController(mockService, logger)
	router := setupTestRouter(ctrl)

	// Configurar mock
	startDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(2024, 1, 31, 23, 59, 59, 0, time.UTC)

	expectedResponse := &model.AnalyticsResponse{
		FarmID: 1,
		Period: model.Period{
			Start: startDate,
			End:   endDate,
		},
		Aggregation: "daily",
		Metrics: model.Metrics{
			TotalIrrigationVolumeMM: 100.5,
			TotalIrrigationEvents:   10,
			AverageEfficiency:       0.85,
			EfficiencyRange: model.EfficiencyRange{
				Min: 0.70,
				Max: 0.95,
			},
		},
		TimeSeries:      []model.TimeSeriesEntry{},
		SectorBreakdown: []model.SectorBreakdown{},
	}

	mockService.On("GetIrrigationAnalytics", mock.Anything, mock.Anything).Return(expectedResponse, nil)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/v1/farms/1/irrigation/analytics?aggregation=daily", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response model.AnalyticsResponse
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, uint(1), response.FarmID)
	assert.Equal(t, "daily", response.Aggregation)
	assert.InDelta(t, 100.5, response.Metrics.TotalIrrigationVolumeMM, 0.01)
}

// TestGetIrrigationAnalytics_InvalidFarmID - Test farm_id inválido
func TestGetIrrigationAnalytics_InvalidFarmID(t *testing.T) {
	logger := zap.NewNop()
	mockService := new(MockService)
	ctrl := NewIrrigationController(mockService, logger)
	router := setupTestRouter(ctrl)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/v1/farms/invalid/irrigation/analytics", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response model.ErrorResponse
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, "INVALID_FARM_ID", response.Code)
}

// TestGetIrrigationAnalytics_InvalidAggregation - Test aggregation inválido
func TestGetIrrigationAnalytics_InvalidAggregation(t *testing.T) {
	logger := zap.NewNop()
	mockService := new(MockService)
	ctrl := NewIrrigationController(mockService, logger)
	router := setupTestRouter(ctrl)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/v1/farms/1/irrigation/analytics?aggregation=invalid", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response model.ErrorResponse
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, "INVALID_AGGREGATION", response.Code)
}

// TestGetIrrigationAnalytics_FarmNotFound - Test granja no encontrada
func TestGetIrrigationAnalytics_FarmNotFound(t *testing.T) {
	logger := zap.NewNop()
	mockService := new(MockService)
	ctrl := NewIrrigationController(mockService, logger)
	router := setupTestRouter(ctrl)

	// Importar el error del servicio
	mockService.On("GetIrrigationAnalytics", mock.Anything, mock.Anything).
		Return(nil, repository.ErrFarmNotFound)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/v1/farms/999/irrigation/analytics", nil)
	router.ServeHTTP(w, req)

	// El controller debería manejar el error del servicio
	assert.Equal(t, http.StatusNotFound, w.Code)
}

// Variable para el error de farm not found en repository
var _ = func() struct{} {
	// Definir error en el paquete repository si no existe
	return struct{}{}
}()
