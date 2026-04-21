package analytics

import (
	"testing"
	"time"

	"mf-analytics/internal/model"
)

func TestCalculateMaxDrawdown(t *testing.T) {
	entries := []model.NAVEntry{
		{NAV: 100, Date: time.Now().Add(-5 * time.Hour)},
		{NAV: 110, Date: time.Now().Add(-4 * time.Hour)},
		{NAV: 90, Date: time.Now().Add(-3 * time.Hour)},
		{NAV: 120, Date: time.Now().Add(-2 * time.Hour)},
		{NAV: 80, Date: time.Now().Add(-1 * time.Hour)},
	}

	// Peaks: 110, 120
	// Drawdown from 110 to 90: (110-90)/110 = 18.18%
	// Drawdown from 120 to 80: (120-80)/120 = 33.33%

	mdd := calculateMaxDrawdown(entries)
	expected := 33.33333333333333
	if mdd < expected-0.01 || mdd > expected+0.01 {
		t.Errorf("expected %v, got %v", expected, mdd)
	}
}

func TestPercentile(t *testing.T) {
	data := []float64{10, 20, 30, 40, 50}
	p50 := percentile(data, 50)
	if p50 != 30 {
		t.Errorf("expected 30, got %v", p50)
	}
}
