package main

import (
	"log"

	"gia-starter-app-V1/internal/infrastructure/config"
	"gia-starter-app-V1/internal/infrastructure/database"
	"gia-starter-app-V1/internal/infrastructure/logger"
	"gia-starter-app-V1/internal/seeder"
)

func main() {
	logger.InitLogger()

	cfg, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	db, err := database.InitDB(&cfg.Database)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}

	log.Println("Starting seeding...")
	if err := seeder.SeedUser(db, cfg.Seed, cfg.App.Env); err != nil {
		log.Fatalf("Admin seeding failed: %v", err)
	}
	if err := seeder.SeedSampleUser(db, cfg.Seed, cfg.App.Env); err != nil {
		log.Fatalf("Sample user seeding failed: %v", err)
	}

	log.Println("✅ Seeding completed successfully")
}
