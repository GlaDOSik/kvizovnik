// @title           Kvizovnik API
// @version         1.0
// @description     Quiz learning application API
// @host            localhost:3000
// @BasePath        /api
package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/ludek/kvizovnik/internal/config"
	"github.com/ludek/kvizovnik/internal/database"
	"github.com/ludek/kvizovnik/internal/handlers"
	"github.com/ludek/kvizovnik/internal/models"
	"github.com/ludek/kvizovnik/internal/repository"
	"github.com/ludek/kvizovnik/internal/routes"
)

func main() {
	configPath := flag.String("config", "config.json", "path to config file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	db, err := database.Connect(&cfg.Database)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	if err := db.AutoMigrate(
		&models.Folder{},
		&models.Media{},
		&models.Quiz{},
		&models.QuizConfig{},
		&models.Question{},
		&models.Answer{},
		&models.Gap{},
		&models.GapChoice{},
		&models.QuizStat{},
	); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	quizRepo := repository.NewQuizRepository(db)
	statsRepo := repository.NewStatsRepository(db)
	configRepo := repository.NewQuizConfigRepository(db)
	folderRepo := repository.NewFolderRepository(db)
	mediaRepo := repository.NewMediaRepository(db)

	quizH := handlers.NewQuizHandler(quizRepo, statsRepo, configRepo)
	folderH := handlers.NewFolderHandler(folderRepo, mediaRepo, cfg.UploadPath)

	app := fiber.New()
	routes.Register(app, quizH, folderH, cfg.UploadPath)

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("server listening on %s", addr)
	log.Fatal(app.Listen(addr))
}
