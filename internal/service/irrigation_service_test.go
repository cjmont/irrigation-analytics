// Package service - Tests unitarios para el servicio de irrigation
package service

import (
	"context"
	"testing"
	"time"

	"irrigation-analytics/internal/model"
	"irrigation-analytics/internal/repository"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

// MockRepository - Mock del repositorio para tests
type MockRepository struct {
	mock.Mock
}

// GetFarmByID - Mock de obtener granja por ID
func (m *MockRepository) GetFarmByID(ctx context.Context, farmID uint) (*model.Farm, error) {
	args := m.Called(ctx, farmID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Farm), args.Error(1)
}

// GetIrrigationAnalytics - Mock de obtener analytics
func (m *MockRepository) GetIrrigationAnalytics(ctx context.Context, req *model.AnalyticsRequest) (*repository.AggregatedData, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.AggregatedData), args.Error(1)
}

// GetTimeSeries - Mock de obtener series temporales
func (m *MockRepository) GetTimeSeries(ctx context.Context, req *model.AnalyticsRequest) ([]repository.TimeSeriesRow, error) {
	args := m.Called(ctx, req)
	return args.Get(0).([]repository.TimeSeriesRow), args.Error(1)
}

// GetSectorBreakdown - Mock de obtener desglose por sector
func (m *MockRepository) GetSectorBreakdown(ctx context.Context, req *model.AnalyticsRequest) ([]repository.SectorBreakdownRow, error) {
	args := m.Called(ctx, req)
	return args.Get(0).([]repository.SectorBreakdownRow), args.Error(1)
}

// TestCalculateChanges - Test del cálculo de cambios porcentuales
func TestCalculateChanges(t *testing.T) {
	logger := zap.NewNop()
	mockRepo := new(MockRepository)
	svc := &irrigationService{repo: mockRepo, logger: logger}

	tests := []struct {
		name     string
		current  *repository.AggregatedData
		previous *repository.AggregatedData
		expected *model.ChangeMetrics
	}{
		{
			name: "positive change",
			current: &repository.AggregatedData{
				TotalVolume:   110,
				TotalEvents:   22,
				AvgEfficiency: 0.88,
			},
			previous: &repository.AggregatedData{
				TotalVolume:   100,
				TotalEvents:   20,
				AvgEfficiency: 0.80,
			},
			expected: func() *model.ChangeMetrics {
				volumeChange := 10.0
				eventsChange := 10.0
				efficiencyChange := 10.0
				return &model.ChangeMetrics{
					VolumeChangePercent:     &volumeChange,
					EventsChangePercent:     &eventsChange,
					EfficiencyChangePercent: &efficiencyChange,
				}
			}(),
		},
		{
			name: "negative change",
			current: &repository.AggregatedData{
				TotalVolume:   90,
				TotalEvents:   18,
				AvgEfficiency: 0.72,
			},
			previous: &repository.AggregatedData{
				TotalVolume:   100,
				TotalEvents:   20,
				AvgEfficiency: 0.80,
			},
			expected: func() *model.ChangeMetrics {
				volumeChange := -10.0
				eventsChange := -10.0
				efficiencyChange := -10.0
				return &model.ChangeMetrics{
					VolumeChangePercent:     &volumeChange,
					EventsChangePercent:     &eventsChange,
					EfficiencyChangePercent: &efficiencyChange,
				}
			}(),
		},
		{
			name: "zero previous values",
			current: &repository.AggregatedData{
				TotalVolume:   100,
				TotalEvents:   20,
				AvgEfficiency: 0.80,
			},
			previous: &repository.AggregatedData{
				TotalVolume:   0,
				TotalEvents:   0,
				AvgEfficiency: 0,
			},
			expected: &model.ChangeMetrics{
				VolumeChangePercent:     nil,
				EventsChangePercent:     nil,
				EfficiencyChangePercent: nil,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := svc.calculateChanges(tt.current, tt.previous)

			if tt.expected.VolumeChangePercent == nil {
				assert.Nil(t, result.VolumeChangePercent)
			} else {
				assert.InDelta(t, *tt.expected.VolumeChangePercent, *result.VolumeChangePercent, 0.01)
			}

			if tt.expected.EventsChangePercent == nil {
				assert.Nil(t, result.EventsChangePercent)
			} else {
				assert.InDelta(t, *tt.expected.EventsChangePercent, *result.EventsChangePercent, 0.01)
			}

			if tt.expected.EfficiencyChangePercent == nil {
				assert.Nil(t, result.EfficiencyChangePercent)
			} else {
				assert.InDelta(t, *tt.expected.EfficiencyChangePercent, *result.EfficiencyChangePercent, 0.01)
			}
		})
	}
}

// TestEfficiencyCalculation - Test del cálculo de eficiencia
func TestEfficiencyCalculation(t *testing.T) {
	tests := []struct {
		name           string
		nominal        float64
		real           float64
		expectedEff    float64
	}{
		{
			name:        "normal efficiency",
			nominal:     100,
			real:        85,
			expectedEff: 0.85,
		},
		{
			name:        "perfect efficiency",
			nominal:     100,
			real:        100,
			expectedEff: 1.0,
		},
		{
			name:        "zero nominal",
			nominal:     0,
			real:        50,
			expectedEff: 0,
		},
		{
			name:        "over 100% efficiency",
			nominal:     100,
			real:        110,
			expectedEff: 1.1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var efficiency float64
			if tt.nominal > 0 {
				efficiency = tt.real / tt.nominal
			}
			assert.InDelta(t, tt.expectedEff, efficiency, 0.001)
		})
	}
}

// TestBuildResponseTimeSeries - Test de construcción de series temporales
func TestBuildResponseTimeSeries(t *testing.T) {
	logger := zap.NewNop()
	mockRepo := new(MockRepository)
	svc := &irrigationService{repo: mockRepo, logger: logger}

	startDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(2024, 1, 31, 23, 59, 59, 0, time.UTC)

	req := &model.AnalyticsRequest{
		FarmID:      1,
		StartDate:   &startDate,
		EndDate:     &endDate,
		Aggregation: "daily",
	}

	farm := &model.Farm{ID: 1, Name: "Test Farm"}
	current := &repository.AggregatedData{
		TotalVolume:   100,
		TotalEvents:   10,
		AvgEfficiency: 0.85,
		MinEfficiency: 0.70,
		MaxEfficiency: 0.95,
	}

	timeSeries := []repository.TimeSeriesRow{
		{Period: "2024-01-01", NominalAmount: 50, RealAmount: 42.5, EventCount: 5},
		{Period: "2024-01-02", NominalAmount: 50, RealAmount: 42.5, EventCount: 5},
	}

	sectorBreakdown := []repository.SectorBreakdownRow{
		{SectorID: 1, SectorName: "Sector A", TotalVolume: 100, AvgEfficiency: 0.85},
	}

	response := svc.buildResponse(req, farm, current, nil, nil, timeSeries, sectorBreakdown)

	assert.Equal(t, uint(1), response.FarmID)
	assert.Equal(t, "daily", response.Aggregation)
	assert.Len(t, response.TimeSeries, 2)
	assert.Equal(t, "2024-01-01", response.TimeSeries[0].Date)
	assert.InDelta(t, 0.85, response.TimeSeries[0].Efficiency, 0.001)
	assert.Len(t, response.SectorBreakdown, 1)
}
