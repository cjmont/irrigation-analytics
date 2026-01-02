// Package service - Capa de lógica de negocio
// Contiene lógica que NO es específica de HTTP ni de BD
package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"irrigation-analytics/internal/model"
	"irrigation-analytics/internal/repository"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// IrrigationService - Interface de operaciones de negocio
type IrrigationService interface {
	GetIrrigationAnalytics(ctx context.Context, req *model.AnalyticsRequest) (*model.AnalyticsResponse, error)
	CreateIrrigationData(ctx context.Context, farmID uint, req *model.CreateIrrigationRequest) (*model.CreateIrrigationResponse, error)  // POST
}

// irrigationService - Implementación del servicio
type irrigationService struct {
	repo   repository.IrrigationRepository
	logger *zap.Logger
}

// NewIrrigationService - Constructor del servicio
func NewIrrigationService(repo repository.IrrigationRepository, logger *zap.Logger) IrrigationService {
	return &irrigationService{
		repo:   repo,
		logger: logger,
	}
}

// Errores personalizados
var ErrFarmNotFound = errors.New("farm not found")
var ErrInvalidDateRange = errors.New("invalid date range: end_date must be after start_date")
var ErrSectorNotFound = errors.New("sector not found")                    // POST
var ErrSectorNotInFarm = errors.New("sector does not belong to this farm") // post
var ErrInvalidTimeRange = errors.New("end_time must be after start_time")  // post

// GetIrrigationAnalytics - Obtiene analytics completos
func (s *irrigationService) GetIrrigationAnalytics(ctx context.Context, req *model.AnalyticsRequest) (*model.AnalyticsResponse, error) {
	// Medimos tiempo de ejecución
	startTime := time.Now()

	// Logger con contexto
	logger := s.logger.With(
		zap.Uint("farm_id", req.FarmID),
		zap.String("aggregation", req.Aggregation),
	)

	logger.Info("starting irrigation analytics request")

	// 1. Validamos que la granja existe
	farm, err := s.repo.GetFarmByID(ctx, req.FarmID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			logger.Warn("farm not found")
			return nil, ErrFarmNotFound
		}
		logger.Error("failed to get farm", zap.Error(err))
		return nil, err
	}

	// 2. Validamos rango de fechas
	if req.StartDate != nil && req.EndDate != nil {
		if req.EndDate.Before(*req.StartDate) {
			logger.Warn("invalid date range")
			return nil, ErrInvalidDateRange
		}
	}

	// 3. Valores por defecto (últimos 30 días)
	if req.StartDate == nil {
		defaultStart := time.Now().AddDate(0, 0, -30)
		req.StartDate = &defaultStart
	}
	if req.EndDate == nil {
		now := time.Now()
		req.EndDate = &now
	}
	if req.Aggregation == "" {
		req.Aggregation = "daily"
	}

	// 4. Obtenemos métricas del período actual
	currentMetrics, err := s.repo.GetIrrigationAnalytics(ctx, req)
	if err != nil {
		logger.Error("failed to get current metrics", zap.Error(err))
		return nil, err
	}

	// 5. Métricas del año anterior (same_period_-1)
	prevYear1Metrics, _ := s.getHistoricalMetrics(ctx, req, 1)

	// 6. Métricas de hace 2 años (same_period_-2)
	prevYear2Metrics, _ := s.getHistoricalMetrics(ctx, req, 2)

	// 7. Serie temporal
	timeSeries, err := s.repo.GetTimeSeries(ctx, req)
	if err != nil {
		logger.Error("failed to get time series", zap.Error(err))
		return nil, err
	}

	// 8. Desglose por sector
	sectorBreakdown, err := s.repo.GetSectorBreakdown(ctx, req)
	if err != nil {
		logger.Error("failed to get sector breakdown", zap.Error(err))
		return nil, err
	}

	// 9. Construimos respuesta
	response := s.buildResponse(req, farm, currentMetrics, prevYear1Metrics, prevYear2Metrics, timeSeries, sectorBreakdown)

	logger.Info("irrigation analytics request completed",
		zap.Duration("duration", time.Since(startTime)),
		zap.Int("events_count", currentMetrics.TotalEvents),
		zap.Int("time_series_count", len(timeSeries)),
	)

	return response, nil
}

// getHistoricalMetrics - Obtiene métricas de período histórico
func (s *irrigationService) getHistoricalMetrics(ctx context.Context, req *model.AnalyticsRequest, yearsBack int) (*repository.AggregatedData, error) {
	// Creamos copia del request con fechas ajustadas
	historicalReq := &model.AnalyticsRequest{
		FarmID:      req.FarmID,
		SectorID:    req.SectorID,
		Aggregation: req.Aggregation,
	}

	// Restamos años a las fechas
	if req.StartDate != nil {
		newStart := req.StartDate.AddDate(-yearsBack, 0, 0)
		historicalReq.StartDate = &newStart
	}
	if req.EndDate != nil {
		newEnd := req.EndDate.AddDate(-yearsBack, 0, 0)
		historicalReq.EndDate = &newEnd
	}

	metrics, err := s.repo.GetIrrigationAnalytics(ctx, historicalReq)
	if err != nil {
		s.logger.Debug("no historical data found",
			zap.Int("years_back", yearsBack),
			zap.Error(err),
		)
		return nil, nil
	}

	if metrics.TotalEvents == 0 {
		return nil, nil
	}

	return metrics, nil
}

// buildResponse - Construye el DTO de respuesta
func (s *irrigationService) buildResponse(
	req *model.AnalyticsRequest,
	farm *model.Farm,
	current *repository.AggregatedData,
	prevYear1 *repository.AggregatedData,
	prevYear2 *repository.AggregatedData,
	timeSeries []repository.TimeSeriesRow,
	sectorBreakdown []repository.SectorBreakdownRow,
) *model.AnalyticsResponse {

	// Métricas principales
	metrics := model.Metrics{
		TotalIrrigationVolumeMM: current.TotalVolume,
		TotalIrrigationEvents:   current.TotalEvents,
		AverageEfficiency:       current.AvgEfficiency,
		EfficiencyRange: model.EfficiencyRange{
			Min: current.MinEfficiency,
			Max: current.MaxEfficiency,
		},
	}

	// Métricas del año anterior
	if prevYear1 != nil {
		metrics.SamePeriodMinus1 = &model.PeriodMetrics{
			TotalIrrigationVolumeMM: prevYear1.TotalVolume,
			TotalIrrigationEvents:   prevYear1.TotalEvents,
			AverageEfficiency:       prevYear1.AvgEfficiency,
			EfficiencyRange: model.EfficiencyRange{
				Min: prevYear1.MinEfficiency,
				Max: prevYear1.MaxEfficiency,
			},
		}
	}

	// Métricas de hace 2 años
	if prevYear2 != nil {
		metrics.SamePeriodMinus2 = &model.PeriodMetrics{
			TotalIrrigationVolumeMM: prevYear2.TotalVolume,
			TotalIrrigationEvents:   prevYear2.TotalEvents,
			AverageEfficiency:       prevYear2.AvgEfficiency,
			EfficiencyRange: model.EfficiencyRange{
				Min: prevYear2.MinEfficiency,
				Max: prevYear2.MaxEfficiency,
			},
		}
	}

	// Comparaciones porcentuales
	if prevYear1 != nil || prevYear2 != nil {
		comparison := &model.PeriodComparison{}
		if prevYear1 != nil {
			comparison.VsSamePeriodMinus1 = s.calculateChanges(current, prevYear1)
		}
		if prevYear2 != nil {
			comparison.VsSamePeriodMinus2 = s.calculateChanges(current, prevYear2)
		}
		metrics.PeriodComparison = comparison
	}

	// Transformamos serie temporal
	timeSeriesEntries := make([]model.TimeSeriesEntry, len(timeSeries))
	for i, row := range timeSeries {
		efficiency := 0.0
		if row.NominalAmount > 0 {
			efficiency = row.RealAmount / row.NominalAmount
		}
		timeSeriesEntries[i] = model.TimeSeriesEntry{
			Date:            row.Period,
			NominalAmountMM: row.NominalAmount,
			RealAmountMM:    row.RealAmount,
			Efficiency:      efficiency,
			EventCount:      row.EventCount,
		}
	}

	// Transformamos desglose por sector
	sectorBreakdownEntries := make([]model.SectorBreakdown, len(sectorBreakdown))
	for i, row := range sectorBreakdown {
		sectorBreakdownEntries[i] = model.SectorBreakdown{
			SectorID:          row.SectorID,
			SectorName:        row.SectorName,
			TotalVolumeMM:     row.TotalVolume,
			AverageEfficiency: row.AvgEfficiency,
		}
	}

	return &model.AnalyticsResponse{
		FarmID: req.FarmID,
		Period: model.Period{
			Start: *req.StartDate,
			End:   *req.EndDate,
		},
		Aggregation:     req.Aggregation,
		Metrics:         metrics,
		TimeSeries:      timeSeriesEntries,
		SectorBreakdown: sectorBreakdownEntries,
	}
}

// calculateChanges - Calcula porcentajes de cambio
func (s *irrigationService) calculateChanges(current, previous *repository.AggregatedData) *model.ChangeMetrics {
	changes := &model.ChangeMetrics{}

	// Cambio de volumen
	if previous.TotalVolume > 0 {
		volumeChange := ((current.TotalVolume - previous.TotalVolume) / previous.TotalVolume) * 100
		changes.VolumeChangePercent = &volumeChange
	}

	// Cambio de eventos
	if previous.TotalEvents > 0 {
		currentEvents := float64(current.TotalEvents)
		previousEvents := float64(previous.TotalEvents)
		eventsChange := ((currentEvents - previousEvents) / previousEvents) * 100
		changes.EventsChangePercent = &eventsChange
	}

	// Cambio de eficiencia
	if previous.AvgEfficiency > 0 {
		efficiencyChange := ((current.AvgEfficiency - previous.AvgEfficiency) / previous.AvgEfficiency) * 100
		changes.EfficiencyChangePercent = &efficiencyChange
	}

	return changes
}

//post
// CreateIrrigationData - Crea un nuevo evento de riego
func (s *irrigationService) CreateIrrigationData(ctx context.Context, farmID uint, req *model.CreateIrrigationRequest) (*model.CreateIrrigationResponse, error) {
    logger := s.logger.With(zap.Uint("farm_id", farmID))
    logger.Info("creating irrigation data")

    // 1. Validar que la finca existe
    _, err := s.repo.GetFarmByID(ctx, farmID)
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, ErrFarmNotFound
        }
        return nil, err
    }

    // 2. Validar que el sector existe
    sector, err := s.repo.GetSectorByID(ctx, req.IrrigationSectorID)
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, ErrSectorNotFound
        }
        return nil, err
    }

    // 3. Validar que el sector pertenece a la finca
    if sector.FarmID != farmID {
        return nil, ErrSectorNotInFarm
    }

    // 4. Parsear fechas
    startTime, err := time.Parse(time.RFC3339, req.StartTime)
    if err != nil {
        return nil, fmt.Errorf("invalid start_time format: %w", err)
    }

    endTime, err := time.Parse(time.RFC3339, req.EndTime)
    if err != nil {
        return nil, fmt.Errorf("invalid end_time format: %w", err)
    }

    // 5. Validar que end_time > start_time
    if endTime.Before(startTime) || endTime.Equal(startTime) {
        return nil, ErrInvalidTimeRange
    }

    // 6. Crear el registro
    irrigationData := &model.IrrigationData{
        FarmID:             farmID,
        IrrigationSectorID: req.IrrigationSectorID,
        StartTime:          startTime,
        EndTime:            endTime,
        NominalAmount:      req.NominalAmount,
        RealAmount:         req.RealAmount,
    }

    err = s.repo.CreateIrrigationData(ctx, irrigationData)
    if err != nil {
        logger.Error("failed to create irrigation data", zap.Error(err))
        return nil, err
    }

    // 7. Calcular eficiencia
    var efficiency float32 = 0
    if req.NominalAmount > 0 {
        efficiency = req.RealAmount / req.NominalAmount
    }

    logger.Info("irrigation data created successfully", zap.Uint("id", irrigationData.ID))

    return &model.CreateIrrigationResponse{
        ID:                 irrigationData.ID,
        FarmID:             farmID,
        IrrigationSectorID: req.IrrigationSectorID,
        StartTime:          startTime.Format(time.RFC3339),
        EndTime:            endTime.Format(time.RFC3339),
        NominalAmountMM:    req.NominalAmount,
        RealAmountMM:       req.RealAmount,
        Efficiency:         efficiency,
        Message:            "irrigation data created successfully",
    }, nil
}