package model

import (
	"time"
)

type Fund struct {
	SchemeCode   int       `json:"scheme_code" db:"scheme_code"`
	SchemeName   string    `json:"scheme_name" db:"scheme_name"`
	SchemeCategory string  `json:"scheme_category" db:"scheme_category"`
	SchemeType     string  `json:"scheme_type" db:"scheme_type"`
	AMC            string  `json:"amc" db:"amc"`
	LastUpdated    time.Time `json:"last_updated" db:"last_updated"`
}

type NAVEntry struct {
	SchemeCode int       `json:"scheme_code" db:"scheme_code"`
	Date       time.Time `json:"date" db:"date"`
	NAV        float64   `json:"nav" db:"nav"`
}

type Analytics struct {
	SchemeCode     int       `json:"scheme_code" db:"scheme_code"`
	Window         string    `json:"window" db:"window"` // 1Y, 3Y, 5Y, 10Y
	MinReturn      float64   `json:"min_return" db:"min_return"`
	MaxReturn      float64   `json:"max_return" db:"max_return"`
	MedianReturn   float64   `json:"median_return" db:"median_return"`
	P25Return      float64   `json:"p25_return" db:"p25_return"`
	P75Return      float64   `json:"p75_return" db:"p75_return"`
	MaxDrawdown    float64   `json:"max_drawdown" db:"max_drawdown"`
	MinCAGR        float64   `json:"min_cagr" db:"min_cagr"`
	MaxCAGR        float64   `json:"max_cagr" db:"max_cagr"`
	MedianCAGR     float64   `json:"median_cagr" db:"median_cagr"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

type SyncStatus struct {
	ID             int       `json:"id" db:"id"`
	SchemeCode     int       `json:"scheme_code" db:"scheme_code"`
	Status         string    `json:"status" db:"status"` // PENDING, IN_PROGRESS, COMPLETED, FAILED
	LastSyncedDate time.Time `json:"last_synced_date" db:"last_synced_date"`
	ErrorMessage   string    `json:"error_message" db:"error_message"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}
