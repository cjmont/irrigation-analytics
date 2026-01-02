// Package model - DTOs (Data Transfer Objects)
// Definen la estructura de datos que la API recibe y envía
package model

import "time"

// AnalyticsRequest - Parámetros de entrada para el endpoint de analytics
type AnalyticsRequest struct {
	FarmID      uint       `json:"farm_id"`                // ID de la granja (del path)
	StartDate   *time.Time `json:"start_date"`             // Fecha inicial (opcional)
	EndDate     *time.Time `json:"end_date"`               // Fecha final (opcional)
	SectorID    *uint      `json:"sector_id"`              // Filtrar por sector (opcional)
	Aggregation string     `json:"aggregation"`            // daily, weekly, monthly
}

// AnalyticsResponse - Respuesta completa del endpoint
type AnalyticsResponse struct {
	FarmID          uint              `json:"farm_id"`
	Period          Period            `json:"period"`
	Aggregation     string            `json:"aggregation"`
	Metrics         Metrics           `json:"metrics"`
	TimeSeries      []TimeSeriesEntry `json:"time_series"`
	SectorBreakdown []SectorBreakdown `json:"sector_breakdown"`
}

// Period - Rango de fechas
type Period struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// Metrics - Métricas calculadas para un período
type Metrics struct {
	TotalIrrigationVolumeMM float64          `json:"total_irrigation_volume_mm"`
	TotalIrrigationEvents   int              `json:"total_irrigation_events"`
	AverageEfficiency       float64          `json:"average_efficiency"`
	EfficiencyRange         EfficiencyRange  `json:"efficiency_range"`
	SamePeriodMinus1        *PeriodMetrics   `json:"same_period_-1,omitempty"`  // Año anterior
	SamePeriodMinus2        *PeriodMetrics   `json:"same_period_-2,omitempty"`  // Hace 2 años
	PeriodComparison        *PeriodComparison `json:"period_comparison,omitempty"`
}

// EfficiencyRange - Rango de eficiencia (min y max)
type EfficiencyRange struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
}

// PeriodMetrics - Métricas simplificadas para períodos históricos
type PeriodMetrics struct {
	TotalIrrigationVolumeMM float64         `json:"total_irrigation_volume_mm"`
	TotalIrrigationEvents   int             `json:"total_irrigation_events"`
	AverageEfficiency       float64         `json:"average_efficiency"`
	EfficiencyRange         EfficiencyRange `json:"efficiency_range"`
}

// PeriodComparison - Comparación porcentual con períodos anteriores
type PeriodComparison struct {
	VsSamePeriodMinus1 *ChangeMetrics `json:"vs_same_period_-1,omitempty"`
	VsSamePeriodMinus2 *ChangeMetrics `json:"vs_same_period_-2,omitempty"`
}

// ChangeMetrics - Porcentajes de cambio entre períodos
// Fórmula: ((actual - anterior) / anterior) * 100
type ChangeMetrics struct {
	VolumeChangePercent     *float64 `json:"volume_change_percent"`
	EventsChangePercent     *float64 `json:"events_change_percent"`
	EfficiencyChangePercent *float64 `json:"efficiency_change_percent"`
}

// TimeSeriesEntry - Una entrada en la serie temporal
type TimeSeriesEntry struct {
	Date            string  `json:"date"`              // Fecha del período
	NominalAmountMM float64 `json:"nominal_amount_mm"` // Agua programada
	RealAmountMM    float64 `json:"real_amount_mm"`    // Agua real
	Efficiency      float64 `json:"efficiency"`        // Eficiencia calculada
	EventCount      int     `json:"event_count"`       // Número de eventos
}

// SectorBreakdown - Métricas desglosadas por sector
type SectorBreakdown struct {
	SectorID          uint    `json:"sector_id"`
	SectorName        string  `json:"sector_name"`
	TotalVolumeMM     float64 `json:"total_volume_mm"`
	AverageEfficiency float64 `json:"average_efficiency"`
}

// ErrorResponse - Estructura estándar para errores
type ErrorResponse struct {
	Error   string                 `json:"error"`
	Code    string                 `json:"code,omitempty"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// POST
// CreateIrrigationRequest - Body del POST para crear evento de riego
type CreateIrrigationRequest struct {
    IrrigationSectorID uint    `json:"irrigation_sector_id" binding:"required"`
    StartTime          string  `json:"start_time" binding:"required"`           // ISO 8601
    EndTime            string  `json:"end_time" binding:"required"`             // ISO 8601
    NominalAmount      float32 `json:"nominal_amount_mm" binding:"required,gt=0"`
    RealAmount         float32 `json:"real_amount_mm" binding:"required,gte=0"`
}

// CreateIrrigationResponse - Respuesta después de crear
type CreateIrrigationResponse struct {
    ID                 uint    `json:"id"`
    FarmID             uint    `json:"farm_id"`
    IrrigationSectorID uint    `json:"irrigation_sector_id"`
    StartTime          string  `json:"start_time"`
    EndTime            string  `json:"end_time"`
    NominalAmountMM    float32 `json:"nominal_amount_mm"`
    RealAmountMM       float32 `json:"real_amount_mm"`
    Efficiency         float32 `json:"efficiency"`
    Message            string  `json:"message"`
}