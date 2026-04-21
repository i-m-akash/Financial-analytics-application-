package service

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"mf-analytics/internal/model"
	"mf-analytics/internal/pkg/analytics"
	"mf-analytics/internal/pkg/mfapi"
	"mf-analytics/internal/repository"
)

type SyncService struct {
	repo   repository.Repository
	client *mfapi.Client

	mu          sync.Mutex
	isSyncing   bool
	lastError   string
	totalFunds  int
	syncedFunds int
}

func NewSyncService(repo repository.Repository, client *mfapi.Client) *SyncService {
	return &SyncService{
		repo:   repo,
		client: client,
	}
}

func (s *SyncService) TriggerSync(ctx context.Context) {
	s.mu.Lock()
	if s.isSyncing {
		s.mu.Unlock()
		return
	}
	s.isSyncing = true
	s.mu.Unlock()

	go s.runSync(context.Background())
}

func (s *SyncService) runSync(ctx context.Context) {
	defer func() {
		s.mu.Lock()
		s.isSyncing = false
		s.mu.Unlock()
	}()

	log.Println("Starting sync process...")
	funds, err := s.client.GetAllFunds(ctx)
	if err != nil {
		s.setError(fmt.Sprintf("failed to get fund list: %v", err))
		return
	}

	s.mu.Lock()
	s.totalFunds = len(funds)
	s.syncedFunds = 0
	s.mu.Unlock()

	for _, f := range funds {
		// Check if already synced recently or if it needs backfill
		status, err := s.repo.GetSyncStatus(ctx, f.SchemeCode)
		if err == nil && status != nil && status.Status == "COMPLETED" {
			// Check if last synced date is today
			if status.LastSyncedDate.Format("2006-01-02") == time.Now().Format("2006-01-02") {
				s.incrementSynced()
				continue
			}
		}

		err = s.syncFund(ctx, f.SchemeCode)
		if err != nil {
			log.Printf("Error syncing fund %d: %v", f.SchemeCode, err)
			_ = s.repo.UpdateSyncStatus(ctx, &model.SyncStatus{
				SchemeCode:   f.SchemeCode,
				Status:       "FAILED",
				ErrorMessage: err.Error(),
				UpdatedAt:    time.Now(),
			})
		} else {
			s.incrementSynced()
		}
	}
	log.Println("Sync process completed.")
}

func (s *SyncService) syncFund(ctx context.Context, code int) error {
	_ = s.repo.UpdateSyncStatus(ctx, &model.SyncStatus{
		SchemeCode: code,
		Status:     "IN_PROGRESS",
		UpdatedAt:  time.Now(),
	})

	fund, navEntries, err := s.client.GetFundDetails(ctx, code)
	if err != nil {
		return err
	}

	// Save fund metadata
	if err := s.repo.UpsertFund(ctx, fund); err != nil {
		return err
	}

	// Save NAV entries
	if err := s.repo.UpsertNAVEntries(ctx, navEntries); err != nil {
		return err
	}

	// Compute and save analytics
	windows := []string{"1Y", "3Y", "5Y", "10Y"}
	for _, w := range windows {
		a := analytics.ComputeAnalytics(code, w, navEntries)
		if a != nil {
			if err := s.repo.UpsertAnalytics(ctx, a); err != nil {
				log.Printf("failed to save analytics for %d window %s: %v", code, w, err)
			}
		}
	}

	return s.repo.UpdateSyncStatus(ctx, &model.SyncStatus{
		SchemeCode:     code,
		Status:         "COMPLETED",
		LastSyncedDate: time.Now(),
		UpdatedAt:      time.Now(),
	})
}

func (s *SyncService) GetStatus() map[string]interface{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	return map[string]interface{}{
		"is_syncing":   s.isSyncing,
		"total_funds":  s.totalFunds,
		"synced_funds": s.syncedFunds,
		"last_error":   s.lastError,
	}
}

func (s *SyncService) setError(msg string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastError = msg
}

func (s *SyncService) incrementSynced() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.syncedFunds++
}
