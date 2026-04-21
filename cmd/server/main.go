package main

import (
	"context"
	"database/sql"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"

	"mf-analytics/internal/api"
	"mf-analytics/internal/pkg/mfapi"
	"mf-analytics/internal/pkg/ratelimit"
	"mf-analytics/internal/repository"
	"mf-analytics/internal/service"
)

func main() {
	// Initialize Database
	db, err := sql.Open("sqlite3", "mf_analytics.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	repo := repository.NewSQLiteRepository(db)
	if err := repo.InitSchema(context.Background()); err != nil {
		log.Fatal(err)
	}

	// Initialize Rate Limiter
	persistence := ratelimit.NewSQLitePersistence(repo)
	limits := []ratelimit.WindowLimit{
		{Window: time.Second, Limit: 2},
		{Window: time.Minute, Limit: 50},
		{Window: time.Hour, Limit: 300},
	}
	limiter := ratelimit.NewRateLimiter("mfapi", limits, persistence)

	// Initialize Clients and Services
	apiClient := mfapi.NewClient(limiter)
	syncService := service.NewSyncService(repo, apiClient)

	// Initialize Handlers
	handler := api.NewHandler(repo, syncService)

	// Setup Router
	r := gin.Default()

	r.GET("/funds", handler.GetFunds)
	r.GET("/funds/:code", handler.GetFundByCode)
	r.GET("/funds/:code/analytics", handler.GetAnalytics)
	r.GET("/funds/rank", handler.GetRankedFunds)
	r.POST("/sync/trigger", handler.TriggerSync)
	r.GET("/sync/status", handler.GetSyncStatus)

	log.Println("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
