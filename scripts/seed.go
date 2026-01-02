// Package main - Script de seeding para generar datos de prueba
package main

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"time"

	"irrigation-analytics/internal/config"
	"irrigation-analytics/internal/model"
	"irrigation-analytics/internal/repository"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	// Inicializar generador aleatorio
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	cfg := config.Load()

	// Conectar a BD
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		log.Fatal("failed to connect to database:", err)
	}

	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	fmt.Println("🌱 Starting database seeding...")

	// Migraciones
	if err := repository.MigrateModels(db); err != nil {
		log.Fatal("failed to migrate:", err)
	}
	fmt.Println("✅ Migrations completed")

	// Verificar si ya hay datos
	var count int64
	db.Model(&model.Farm{}).Count(&count)
	if count > 0 {
		fmt.Println("⚠️  Database already has data. Skipping seed.")
		os.Exit(0)
	}

	// Crear granjas
	farms := []model.Farm{
		{Name: "Green Valley Farm"},
		{Name: "Sunrise Agriculture"},
	}
	if err := db.Create(&farms).Error; err != nil {
		log.Fatal("failed to create farms:", err)
	}
	fmt.Printf("✅ Created %d farms\n", len(farms))

	// Crear sectores
	var allSectors []model.IrrigationSector
	sectorNames := []string{"Sector A - North", "Sector B - South", "Sector C - East"}

	for _, farm := range farms {
		for _, name := range sectorNames {
			allSectors = append(allSectors, model.IrrigationSector{
				FarmID: farm.ID,
				Name:   name,
			})
		}
	}
	if err := db.Create(&allSectors).Error; err != nil {
		log.Fatal("failed to create sectors:", err)
	}
	fmt.Printf("✅ Created %d irrigation sectors\n", len(allSectors))

	// Generar datos de riego (3 años)
	fmt.Println("🔄 Generating irrigation data...")

	startDate := time.Now().AddDate(-3, 0, 0)
	endDate := time.Now()
	totalDays := int(endDate.Sub(startDate).Hours() / 24)

	var irrigationData []model.IrrigationData
	batchSize := 500

	for day := 0; day < totalDays; day++ {
		currentDate := startDate.AddDate(0, 0, day)

		for _, sector := range allSectors {
			eventsForDay := rng.Intn(4) // 0-3 eventos por día

			for event := 0; event < eventsForDay; event++ {
				startHour := 6 + rng.Intn(12)
				startMinute := rng.Intn(60)

				eventStart := time.Date(
					currentDate.Year(),
					currentDate.Month(),
					currentDate.Day(),
					startHour, startMinute, 0, 0,
					time.UTC,
				)

				durationMinutes := 30 + rng.Intn(90)
				eventEnd := eventStart.Add(time.Duration(durationMinutes) * time.Minute)

				nominalAmount := 5.0 + rng.Float32()*20.0
				efficiency := 0.7 + rng.Float32()*0.3

				// Edge cases
				if rng.Float32() < 0.05 {
					efficiency = 0.3 + rng.Float32()*0.4
				}
				if rng.Float32() < 0.02 {
					efficiency = 1.0 + rng.Float32()*0.1
				}

				realAmount := nominalAmount * efficiency

				irrigationData = append(irrigationData, model.IrrigationData{
					FarmID:             sector.FarmID,
					IrrigationSectorID: sector.ID,
					StartTime:          eventStart,
					EndTime:            eventEnd,
					NominalAmount:      float32(nominalAmount),
					RealAmount:         float32(realAmount),
				})

				if len(irrigationData) >= batchSize {
					if err := db.Create(&irrigationData).Error; err != nil {
						log.Fatal("failed to create irrigation data:", err)
					}
					fmt.Printf("\r   Inserted %d records...", (day/10+1)*batchSize)
					irrigationData = irrigationData[:0]
				}
			}
		}
	}

	// Insertar registros restantes
	if len(irrigationData) > 0 {
		if err := db.Create(&irrigationData).Error; err != nil {
			log.Fatal("failed to create irrigation data:", err)
		}
	}

	var totalRecords int64
	db.Model(&model.IrrigationData{}).Count(&totalRecords)

	fmt.Printf("\n✅ Created %d irrigation data records\n", totalRecords)
	fmt.Println("🎉 Seeding completed!")
	fmt.Println("")
	fmt.Println("📊 Summary:")
	fmt.Printf("   - Farms: %d\n", len(farms))
	fmt.Printf("   - Sectors: %d\n", len(allSectors))
	fmt.Printf("   - Irrigation records: %d\n", totalRecords)
	fmt.Printf("   - Date range: %s to %s\n",
		startDate.Format("2006-01-02"),
		endDate.Format("2006-01-02"),
	)
}
