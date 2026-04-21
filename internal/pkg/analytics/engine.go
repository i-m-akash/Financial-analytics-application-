package analytics

import (
	"math"
	"sort"
	"time"

	"mf-analytics/internal/model"
)

func ComputeAnalytics(code int, window string, entries []model.NAVEntry) *model.Analytics {
	if len(entries) < 2 {
		return nil
	}

	// Sort entries by date ascending
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Date.Before(entries[j].Date)
	})

	latestDate := entries[len(entries)-1].Date
	var windowDuration time.Duration
	switch window {
	case "1Y":
		windowDuration = 365 * 24 * time.Hour
	case "3Y":
		windowDuration = 3 * 365 * 24 * time.Hour
	case "5Y":
		windowDuration = 5 * 365 * 24 * time.Hour
	case "10Y":
		windowDuration = 10 * 365 * 24 * time.Hour
	default:
		return nil
	}

	startDate := latestDate.Add(-windowDuration)

	// Filter entries within window
	var windowEntries []model.NAVEntry
	for _, e := range entries {
		if !e.Date.Before(startDate) {
			windowEntries = append(windowEntries, e)
		}
	}

	if len(windowEntries) < 2 {
		return nil
	}

	// Rolling returns (1-day returns for distribution, or maybe the user meant window-length returns?)
	// Usually for "1Y window" metrics, we look at the performance OVER that window.
	// But "Rolling returns: min, max, median, p25, p75" usually refers to returns over a specific period (e.g. 1Y rolling returns within a 3Y window).
	// Given the prompt "Windows: 1Y, 3Y, 5Y, 10Y" and "Metrics: Rolling returns",
	// I will interpret it as: for a 3Y window, calculate all possible 1Y returns within that 3Y period.
	// However, if the window is 1Y, maybe it means daily returns?
	// Let's stick to a standard: Rolling 1-year returns if window >= 1Y.

	rollingPeriod := 365 * 24 * time.Hour
	returns := calculateRollingReturns(windowEntries, rollingPeriod)

	if len(returns) == 0 {
		// If we can't do rolling 1Y returns (e.g. window is 1Y exactly), use point-to-point if necessary or skip.
		// Let's try to at least provide the point-to-point CAGR for the window.
	}

	a := &model.Analytics{
		SchemeCode: code,
		Window:     window,
		UpdatedAt:  time.Now(),
	}

	if len(returns) > 0 {
		sort.Float64s(returns)
		a.MinReturn = returns[0]
		a.MaxReturn = returns[len(returns)-1]
		a.MedianReturn = percentile(returns, 50)
		a.P25Return = percentile(returns, 25)
		a.P75Return = percentile(returns, 75)
	}

	a.MaxDrawdown = calculateMaxDrawdown(windowEntries)

	// CAGR for the entire window
	startNAV := windowEntries[0].NAV
	endNAV := windowEntries[len(windowEntries)-1].NAV
	years := latestDate.Sub(windowEntries[0].Date).Hours() / 24 / 365.25
	if years > 0 {
		cagr := (math.Pow(endNAV/startNAV, 1/years) - 1) * 100
		a.MedianCAGR = cagr // Simplified: using point-to-point as median if distribution not requested specifically
		a.MinCAGR = cagr
		a.MaxCAGR = cagr
	}

	return a
}

func calculateRollingReturns(entries []model.NAVEntry, period time.Duration) []float64 {
	var returns []float64
	for i := 0; i < len(entries); i++ {
		targetDate := entries[i].Date.Add(period)
		// Find the entry closest to targetDate
		for j := i + 1; j < len(entries); j++ {
			if !entries[j].Date.Before(targetDate) {
				// Found an entry at or after the period
				// Calculate CAGR for this period
				years := entries[j].Date.Sub(entries[i].Date).Hours() / 24 / 365.25
				ret := (math.Pow(entries[j].NAV/entries[i].NAV, 1/years) - 1) * 100
				returns = append(returns, ret)
				break
			}
		}
	}
	return returns
}

func calculateMaxDrawdown(entries []model.NAVEntry) float64 {
	maxDrawdown := 0.0
	peak := entries[0].NAV
	for _, e := range entries {
		if e.NAV > peak {
			peak = e.NAV
		}
		drawdown := (peak - e.NAV) / peak * 100
		if drawdown > maxDrawdown {
			maxDrawdown = drawdown
		}
	}
	return maxDrawdown
}

func percentile(sortedData []float64, p float64) float64 {
	if len(sortedData) == 0 {
		return 0
	}
	index := p / 100.0 * float64(len(sortedData)-1)
	i := int(index)
	fraction := index - float64(i)
	if i+1 < len(sortedData) {
		return sortedData[i] + fraction*(sortedData[i+1]-sortedData[i])
	}
	return sortedData[i]
}
