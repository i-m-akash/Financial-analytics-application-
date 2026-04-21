package repository

import (
	"context"
	"database/sql"
	"time"

	"mf-analytics/internal/model"
)

type Repository interface {
	// Fund operations
	UpsertFund(ctx context.Context, fund *model.Fund) error
	GetFunds(ctx context.Context, category, amc string) ([]model.Fund, error)
	GetFundByCode(ctx context.Context, code int) (*model.Fund, error)

	// NAV operations
	UpsertNAVEntries(ctx context.Context, entries []model.NAVEntry) error
	GetNAVHistory(ctx context.Context, code int) ([]model.NAVEntry, error)
	GetLatestNAV(ctx context.Context, code int) (*model.NAVEntry, error)

	// Analytics operations
	UpsertAnalytics(ctx context.Context, analytics *model.Analytics) error
	GetAnalytics(ctx context.Context, code int, window string) (*model.Analytics, error)
	GetRankedFunds(ctx context.Context, category, window, sortBy string, limit int) ([]model.Analytics, error)

	// Sync operations
	UpdateSyncStatus(ctx context.Context, status *model.SyncStatus) error
	GetSyncStatus(ctx context.Context, code int) (*model.SyncStatus, error)
	GetAllSyncStatuses(ctx context.Context) ([]model.SyncStatus, error)

	// Rate limiter persistence
	SaveRateLimitState(ctx context.Context, key string, value string) error
	GetRateLimitState(ctx context.Context, key string) (string, error)
}

type SQLiteRepository struct {
	db *sql.DB
}

func NewSQLiteRepository(db *sql.DB) *SQLiteRepository {
	return &SQLiteRepository{db: db}
}

func (r *SQLiteRepository) InitSchema(ctx context.Context) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS funds (
			scheme_code INTEGER PRIMARY KEY,
			scheme_name TEXT,
			scheme_category TEXT,
			scheme_type TEXT,
			amc TEXT,
			last_updated DATETIME
		)`,
		`CREATE TABLE IF NOT EXISTS nav_history (
			scheme_code INTEGER,
			date DATE,
			nav REAL,
			PRIMARY KEY (scheme_code, date)
		)`,
		`CREATE TABLE IF NOT EXISTS analytics (
			scheme_code INTEGER,
			window TEXT,
			min_return REAL,
			max_return REAL,
			median_return REAL,
			p25_return REAL,
			p75_return REAL,
			max_drawdown REAL,
			min_cagr REAL,
			max_cagr REAL,
			median_cagr REAL,
			updated_at DATETIME,
			PRIMARY KEY (scheme_code, window)
		)`,
		`CREATE TABLE IF NOT EXISTS sync_status (
			scheme_code INTEGER PRIMARY KEY,
			status TEXT,
			last_synced_date DATE,
			error_message TEXT,
			updated_at DATETIME
		)`,
		`CREATE TABLE IF NOT EXISTS rate_limiter_state (
			key TEXT PRIMARY KEY,
			value TEXT,
			updated_at DATETIME
		)`,
	}

	for _, q := range queries {
		if _, err := r.db.ExecContext(ctx, q); err != nil {
			return err
		}
	}
	return nil
}

// Implementation of methods...
func (r *SQLiteRepository) UpsertFund(ctx context.Context, fund *model.Fund) error {
	query := `INSERT INTO funds (scheme_code, scheme_name, scheme_category, scheme_type, amc, last_updated)
			  VALUES (?, ?, ?, ?, ?, ?)
			  ON CONFLICT(scheme_code) DO UPDATE SET
			  scheme_name=excluded.scheme_name,
			  scheme_category=excluded.scheme_category,
			  scheme_type=excluded.scheme_type,
			  amc=excluded.amc,
			  last_updated=excluded.last_updated`
	_, err := r.db.ExecContext(ctx, query, fund.SchemeCode, fund.SchemeName, fund.SchemeCategory, fund.SchemeType, fund.AMC, fund.LastUpdated)
	return err
}

func (r *SQLiteRepository) GetFunds(ctx context.Context, category, amc string) ([]model.Fund, error) {
	query := "SELECT scheme_code, scheme_name, scheme_category, scheme_type, amc, last_updated FROM funds WHERE 1=1"
	args := []interface{}{}
	if category != "" {
		query += " AND scheme_category = ?"
		args = append(args, category)
	}
	if amc != "" {
		query += " AND amc = ?"
		args = append(args, amc)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var funds []model.Fund
	for rows.Next() {
		var f model.Fund
		if err := rows.Scan(&f.SchemeCode, &f.SchemeName, &f.SchemeCategory, &f.SchemeType, &f.AMC, &f.LastUpdated); err != nil {
			return nil, err
		}
		funds = append(funds, f)
	}
	return funds, nil
}

func (r *SQLiteRepository) GetFundByCode(ctx context.Context, code int) (*model.Fund, error) {
	var f model.Fund
	err := r.db.QueryRowContext(ctx, "SELECT scheme_code, scheme_name, scheme_category, scheme_type, amc, last_updated FROM funds WHERE scheme_code = ?", code).
		Scan(&f.SchemeCode, &f.SchemeName, &f.SchemeCategory, &f.SchemeType, &f.AMC, &f.LastUpdated)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &f, err
}

func (r *SQLiteRepository) UpsertNAVEntries(ctx context.Context, entries []model.NAVEntry) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, `INSERT INTO nav_history (scheme_code, date, nav) VALUES (?, ?, ?)
										ON CONFLICT(scheme_code, date) DO UPDATE SET nav=excluded.nav`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, entry := range entries {
		if _, err := stmt.ExecContext(ctx, entry.SchemeCode, entry.Date.Format("2006-01-02"), entry.NAV); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *SQLiteRepository) GetNAVHistory(ctx context.Context, code int) ([]model.NAVEntry, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT scheme_code, date, nav FROM nav_history WHERE scheme_code = ? ORDER BY date ASC", code)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []model.NAVEntry
	for rows.Next() {
		var e model.NAVEntry
		var dateStr string
		if err := rows.Scan(&e.SchemeCode, &dateStr, &e.NAV); err != nil {
			return nil, err
		}
		e.Date, _ = time.Parse("2006-01-02", dateStr)
		entries = append(entries, e)
	}
	return entries, nil
}

func (r *SQLiteRepository) GetLatestNAV(ctx context.Context, code int) (*model.NAVEntry, error) {
	var e model.NAVEntry
	var dateStr string
	err := r.db.QueryRowContext(ctx, "SELECT scheme_code, date, nav FROM nav_history WHERE scheme_code = ? ORDER BY date DESC LIMIT 1", code).
		Scan(&e.SchemeCode, &dateStr, &e.NAV)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	e.Date, _ = time.Parse("2006-01-02", dateStr)
	return &e, nil
}

func (r *SQLiteRepository) UpsertAnalytics(ctx context.Context, a *model.Analytics) error {
	query := `INSERT INTO analytics (scheme_code, window, min_return, max_return, median_return, p25_return, p75_return, max_drawdown, min_cagr, max_cagr, median_cagr, updated_at)
			  VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			  ON CONFLICT(scheme_code, window) DO UPDATE SET
			  min_return=excluded.min_return, max_return=excluded.max_return, median_return=excluded.median_return,
			  p25_return=excluded.p25_return, p75_return=excluded.p75_return, max_drawdown=excluded.max_drawdown,
			  min_cagr=excluded.min_cagr, max_cagr=excluded.max_cagr, median_cagr=excluded.median_cagr, updated_at=excluded.updated_at`
	_, err := r.db.ExecContext(ctx, query, a.SchemeCode, a.Window, a.MinReturn, a.MaxReturn, a.MedianReturn, a.P25Return, a.P75Return, a.MaxDrawdown, a.MinCAGR, a.MaxCAGR, a.MedianCAGR, a.UpdatedAt)
	return err
}

func (r *SQLiteRepository) GetAnalytics(ctx context.Context, code int, window string) (*model.Analytics, error) {
	var a model.Analytics
	err := r.db.QueryRowContext(ctx, `SELECT scheme_code, window, min_return, max_return, median_return,
			p25_return, p75_return, max_drawdown, min_cagr, max_cagr, median_cagr, updated_at
			FROM analytics WHERE scheme_code = ? AND window = ?`, code, window).
		Scan(&a.SchemeCode, &a.Window, &a.MinReturn, &a.MaxReturn, &a.MedianReturn, &a.P25Return, &a.P75Return, &a.MaxDrawdown, &a.MinCAGR, &a.MaxCAGR, &a.MedianCAGR, &a.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &a, err
}

func (r *SQLiteRepository) GetRankedFunds(ctx context.Context, category, window, sortBy string, limit int) ([]model.Analytics, error) {
	// Note: Joins with funds table to filter by category
	query := `SELECT a.scheme_code, a.window, a.min_return, a.max_return, a.median_return,
			  a.p25_return, a.p75_return, a.max_drawdown, a.min_cagr, a.max_cagr, a.median_cagr, a.updated_at
			  FROM analytics a JOIN funds f ON a.scheme_code = f.scheme_code
			  WHERE f.scheme_category = ? AND a.window = ?`

	if sortBy == "median_return" {
		query += " ORDER BY a.median_return DESC"
	} else if sortBy == "max_drawdown" {
		query += " ORDER BY a.max_drawdown ASC"
	}

	query += " LIMIT ?"

	rows, err := r.db.QueryContext(ctx, query, category, window, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []model.Analytics
	for rows.Next() {
		var a model.Analytics
		if err := rows.Scan(&a.SchemeCode, &a.Window, &a.MinReturn, &a.MaxReturn, &a.MedianReturn, &a.P25Return, &a.P75Return, &a.MaxDrawdown, &a.MinCAGR, &a.MaxCAGR, &a.MedianCAGR, &a.UpdatedAt); err != nil {
			return nil, err
		}
		results = append(results, a)
	}
	return results, nil
}

func (r *SQLiteRepository) UpdateSyncStatus(ctx context.Context, s *model.SyncStatus) error {
	query := `INSERT INTO sync_status (scheme_code, status, last_synced_date, error_message, updated_at)
			  VALUES (?, ?, ?, ?, ?)
			  ON CONFLICT(scheme_code) DO UPDATE SET
			  status=excluded.status, last_synced_date=excluded.last_synced_date,
			  error_message=excluded.error_message, updated_at=excluded.updated_at`
	_, err := r.db.ExecContext(ctx, query, s.SchemeCode, s.Status, s.LastSyncedDate.Format("2006-01-02"), s.ErrorMessage, s.UpdatedAt)
	return err
}

func (r *SQLiteRepository) GetSyncStatus(ctx context.Context, code int) (*model.SyncStatus, error) {
	var s model.SyncStatus
	var lastSyncedStr string
	err := r.db.QueryRowContext(ctx, "SELECT scheme_code, status, last_synced_date, error_message, updated_at FROM sync_status WHERE scheme_code = ?", code).
		Scan(&s.SchemeCode, &s.Status, &lastSyncedStr, &s.ErrorMessage, &s.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	s.LastSyncedDate, _ = time.Parse("2006-01-02", lastSyncedStr)
	return &s, nil
}

func (r *SQLiteRepository) GetAllSyncStatuses(ctx context.Context) ([]model.SyncStatus, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT scheme_code, status, last_synced_date, error_message, updated_at FROM sync_status")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []model.SyncStatus
	for rows.Next() {
		var s model.SyncStatus
		var lastSyncedStr string
		if err := rows.Scan(&s.SchemeCode, &s.Status, &lastSyncedStr, &s.ErrorMessage, &s.UpdatedAt); err != nil {
			return nil, err
		}
		s.LastSyncedDate, _ = time.Parse("2006-01-02", lastSyncedStr)
		results = append(results, s)
	}
	return results, nil
}

func (r *SQLiteRepository) SaveRateLimitState(ctx context.Context, key string, value string) error {
	query := `INSERT INTO rate_limiter_state (key, value, updated_at)
			  VALUES (?, ?, ?)
			  ON CONFLICT(key) DO UPDATE SET value=excluded.value, updated_at=excluded.updated_at`
	_, err := r.db.ExecContext(ctx, query, key, value, time.Now())
	return err
}

func (r *SQLiteRepository) GetRateLimitState(ctx context.Context, key string) (string, error) {
	var val string
	err := r.db.QueryRowContext(ctx, "SELECT value FROM rate_limiter_state WHERE key = ?", key).Scan(&val)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return val, err
}
