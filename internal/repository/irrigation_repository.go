package repository

import (
	"context"

	"irrigation-analytics/internal/model"

	"gorm.io/gorm"
)

type IrrigationRepository interface {
	GetFarmByID(ctx context.Context, farmID uint) (*model.Farm, error)
	GetIrrigationAnalytics(ctx context.Context, req *model.AnalyticsRequest) (*AggregatedData, error)
	GetTimeSeries(ctx context.Context, req *model.AnalyticsRequest) ([]TimeSeriesRow, error)
	GetSectorBreakdown(ctx context.Context, req *model.AnalyticsRequest) ([]SectorBreakdownRow, error)
	GetSectorByID(ctx context.Context, sectorID uint) (*model.IrrigationSector, error)  // POST
    CreateIrrigationData(ctx context.Context, data *model.IrrigationData) error         // POST
}

type AggregatedData struct {
	TotalVolume   float64
	TotalEvents   int
	AvgEfficiency float64
	MinEfficiency float64
	MaxEfficiency float64
}

type TimeSeriesRow struct {
	Period        string
	NominalAmount float64
	RealAmount    float64
	EventCount    int
}

type SectorBreakdownRow struct {
	SectorID      uint
	SectorName    string
	TotalVolume   float64
	AvgEfficiency float64
}

type irrigationRepository struct {
	db *gorm.DB
}

func NewIrrigationRepository(db *gorm.DB) IrrigationRepository {
	return &irrigationRepository{db: db}
}

func (r *irrigationRepository) GetFarmByID(ctx context.Context, farmID uint) (*model.Farm, error) {
	var farm model.Farm
	err := r.db.WithContext(ctx).First(&farm, farmID).Error
	if err != nil {
		return nil, err
	}
	return &farm, nil
}

func (r *irrigationRepository) GetIrrigationAnalytics(ctx context.Context, req *model.AnalyticsRequest) (*AggregatedData, error) {
	var result AggregatedData

	query := r.db.WithContext(ctx).
		Model(&model.IrrigationData{}).
		Select(`
			COALESCE(SUM(real_amount), 0) as total_volume,
			COUNT(*) as total_events,
			COALESCE(AVG(CASE WHEN nominal_amount > 0 THEN real_amount / nominal_amount ELSE 0 END), 0) as avg_efficiency,
			COALESCE(MIN(CASE WHEN nominal_amount > 0 THEN real_amount / nominal_amount ELSE 0 END), 0) as min_efficiency,
			COALESCE(MAX(CASE WHEN nominal_amount > 0 THEN real_amount / nominal_amount ELSE 0 END), 0) as max_efficiency
		`)

	query = r.applyFilters(query, req)

	err := query.Scan(&result).Error
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (r *irrigationRepository) GetTimeSeries(ctx context.Context, req *model.AnalyticsRequest) ([]TimeSeriesRow, error) {
	var results []TimeSeriesRow

	dateFormat := r.getDateFormat(req.Aggregation)

	query := r.db.WithContext(ctx).
		Model(&model.IrrigationData{}).
		Select(`
			`+dateFormat+` as period,
			COALESCE(SUM(nominal_amount), 0) as nominal_amount,
			COALESCE(SUM(real_amount), 0) as real_amount,
			COUNT(*) as event_count
		`).
		Group("period").
		Order("period")

	query = r.applyFilters(query, req)

	err := query.Find(&results).Error
	if err != nil {
		return nil, err
	}

	return results, nil
}

func (r *irrigationRepository) GetSectorBreakdown(ctx context.Context, req *model.AnalyticsRequest) ([]SectorBreakdownRow, error) {
	var results []SectorBreakdownRow

	query := r.db.WithContext(ctx).
		Model(&model.IrrigationData{}).
		Select(`
			irrigation_data.irrigation_sector_id as sector_id,
			irrigation_sectors.name as sector_name,
			COALESCE(SUM(irrigation_data.real_amount), 0) as total_volume,
			COALESCE(AVG(CASE WHEN irrigation_data.nominal_amount > 0 
				THEN irrigation_data.real_amount / irrigation_data.nominal_amount 
				ELSE 0 END), 0) as avg_efficiency
		`).
		Joins("INNER JOIN irrigation_sectors ON irrigation_data.irrigation_sector_id = irrigation_sectors.id").
		Group("irrigation_data.irrigation_sector_id, irrigation_sectors.name").
		Order("irrigation_data.irrigation_sector_id")

	query = r.applyFiltersSectorBreakdown(query, req)

	err := query.Find(&results).Error
	if err != nil {
		return nil, err
	}

	return results, nil
}

func (r *irrigationRepository) applyFilters(query *gorm.DB, req *model.AnalyticsRequest) *gorm.DB {
	query = query.Where("farm_id = ?", req.FarmID)

	if req.StartDate != nil {
		query = query.Where("start_time >= ?", *req.StartDate)
	}

	if req.EndDate != nil {
		query = query.Where("start_time <= ?", *req.EndDate)
	}

	if req.SectorID != nil {
		query = query.Where("irrigation_sector_id = ?", *req.SectorID)
	}

	return query
}

func (r *irrigationRepository) applyFiltersSectorBreakdown(query *gorm.DB, req *model.AnalyticsRequest) *gorm.DB {
	query = query.Where("irrigation_data.farm_id = ?", req.FarmID)

	if req.StartDate != nil {
		query = query.Where("irrigation_data.start_time >= ?", *req.StartDate)
	}

	if req.EndDate != nil {
		query = query.Where("irrigation_data.start_time <= ?", *req.EndDate)
	}

	if req.SectorID != nil {
		query = query.Where("irrigation_data.irrigation_sector_id = ?", *req.SectorID)
	}

	return query
}

func (r *irrigationRepository) getDateFormat(aggregation string) string {
	switch aggregation {
	case "weekly":
		return "TO_CHAR(start_time, 'IYYY-\"W\"IW')"
	case "monthly":
		return "TO_CHAR(start_time, 'YYYY-MM')"
	default:
		return "TO_CHAR(start_time, 'YYYY-MM-DD')"
	}
}

func CreateIndexes(db *gorm.DB) error {
	err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_irrigation_data_farm_time 
		ON irrigation_data (farm_id, start_time)
	`).Error
	if err != nil {
		return err
	}

	err = db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_irrigation_data_sector_time 
		ON irrigation_data (irrigation_sector_id, start_time)
	`).Error
	if err != nil {
		return err
	}

	err = db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_irrigation_data_farm_sector_time 
		ON irrigation_data (farm_id, irrigation_sector_id, start_time)
	`).Error
	if err != nil {
		return err
	}

	return nil
}

func MigrateModels(db *gorm.DB) error {
	err := db.AutoMigrate(
		&model.Farm{},
		&model.IrrigationSector{},
		&model.IrrigationData{},
	)
	if err != nil {
		return err
	}

	return CreateIndexes(db)
}

// GetSectorByID - Obtiene un sector por ID
func (r *irrigationRepository) GetSectorByID(ctx context.Context, sectorID uint) (*model.IrrigationSector, error) {
    var sector model.IrrigationSector
    err := r.db.WithContext(ctx).First(&sector, sectorID).Error
    if err != nil {
        return nil, err
    }
    return &sector, nil
}

// CreateIrrigationData - Inserta un nuevo evento de riego
func (r *irrigationRepository) CreateIrrigationData(ctx context.Context, data *model.IrrigationData) error {
    return r.db.WithContext(ctx).Create(data).Error
}