// Package model - Define las estructuras que representan las tablas de la BD
// GORM usa estas estructuras para crear tablas y mapear resultados
package model

import (
	"time" // Paquete estándar para manejar fechas y tiempos
)

// Farm - Representa una granja/finca en el sistema
// GORM creará una tabla llamada "farms"
type Farm struct {
	// ID - Clave primaria autoincremental
	// `gorm:"primaryKey"` indica que es la clave primaria
	ID uint `gorm:"primaryKey" json:"id"`

	// Name - Nombre de la granja
	// `gorm:"not null"` crea restricción NOT NULL
	Name string `gorm:"not null" json:"name"`

	// Timestamps automáticos de GORM
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// IrrigationSector - Representa un sector de riego dentro de una granja
type IrrigationSector struct {
	ID uint `gorm:"primaryKey" json:"id"`

	// FarmID - Clave foránea a farms
	// `index` crea un índice para JOINs más rápidos
	FarmID uint `gorm:"not null;index" json:"farm_id"`

	Name string `gorm:"not null" json:"name"`

	// Relación con Farm para eager loading
	Farm Farm `gorm:"foreignKey:FarmID" json:"farm,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// IrrigationData - Almacena eventos de riego individuales
// Esta tabla puede crecer a millones de filas
type IrrigationData struct {
	ID uint `gorm:"primaryKey" json:"id"`

	// FarmID - Desnormalización para queries más rápidos
	FarmID uint `gorm:"not null;index" json:"farm_id"`

	// IrrigationSectorID - Sector donde ocurrió el riego
	IrrigationSectorID uint `gorm:"not null;index" json:"irrigation_sector_id"`

	// StartTime - Inicio del evento de riego (indexado para rangos de fecha)
	StartTime time.Time `gorm:"not null;index" json:"start_time"`

	// EndTime - Fin del evento de riego
	EndTime time.Time `gorm:"not null" json:"end_time"`

	// NominalAmount - Agua programada en milímetros
	// numeric(10,2) = 10 dígitos, 2 decimales
	NominalAmount float32 `gorm:"type:numeric(10,2)" json:"nominal_amount_mm"`

	// RealAmount - Agua realmente aplicada en milímetros
	RealAmount float32 `gorm:"type:numeric(10,2)" json:"real_amount_mm"`

	// Relaciones para eager loading
	Farm             Farm             `gorm:"foreignKey:FarmID" json:"farm,omitempty"`
	IrrigationSector IrrigationSector `gorm:"foreignKey:IrrigationSectorID" json:"irrigation_sector,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName - Personaliza el nombre de la tabla
func (IrrigationData) TableName() string {
	return "irrigation_data"
}

// Efficiency - Calcula la eficiencia del riego
// Retorna valor entre 0 y 1 (0% a 100%)
func (i *IrrigationData) Efficiency() float32 {
	if i.NominalAmount == 0 {
		return 0
	}
	return i.RealAmount / i.NominalAmount
}
