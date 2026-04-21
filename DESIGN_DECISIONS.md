# Mutual Fund Analytics Service - Design Decisions

## 1. Rate Limiting Strategy
The system implements a **Multi-Window Token Bucket/Sliding Window** inspired rate limiter.
- **Rules**: 2 req/sec, 50 req/min, 300 req/hour.
- **Correctness**: It keeps a history of request timestamps. For every request, it checks if adding a new request would violate any of the three windows. If so, it calculates the minimum wait time until the oldest request in the limiting window expires.
- **Burst Prevention**: By enforcing the per-second limit (2 req/s), we naturally smooth out bursts that might otherwise happen if we only had a per-minute or per-hour limit.
- **Persistence**: The request history is persisted in SQLite after every successful request. This ensures that if the service restarts, it doesn't "forget" the previous requests and violate the hour/minute limits.

## 2. Backfill and Sync Strategy
- **Initial Load (Backfill)**: On first run or manual trigger, the system fetches all available funds. For each fund, it fetches the full history (up to 10 years).
- **Incremental Sync**: The system tracks the `LastSyncedDate` for each fund. It skipped funds already synced today.
- **Resumability**: Every fund's sync status is tracked in the `sync_status` table (`PENDING`, `IN_PROGRESS`, `COMPLETED`, `FAILED`). If the process crashes, it can resume by checking which funds are not yet `COMPLETED` for the current day.

## 3. Storage Schema (SQLite)
- **funds**: Stores metadata (Scheme Name, Category, AMC, etc.).
- **nav_history**: Time-series data of Daily NAV. Indexed by `(scheme_code, date)`.
- **analytics**: Precomputed metrics for 1Y, 3Y, 5Y, 10Y windows.
- **sync_status**: Tracks the pipeline progress for each fund.
- **rate_limiter_state**: Stores the serialized history of request timestamps.

## 4. Precompute vs On-Demand
- **Choice**: **Precompute**.
- **Reasoning**: To meet the < 200ms API response time constraint. Calculating 10-year rolling returns and drawdowns on-the-fly for every request would be computationally expensive and slow.
- **Trade-off**: Slightly higher storage usage and increased ingestion time, but significantly better user experience and API performance.

## 5. Analytics Engine
- **Rolling Returns**: Calculated as CAGR for every possible 1-year period within the window (e.g., 3Y window yields ~730 1-year rolling return samples).
- **Max Drawdown**: Calculated by tracking the peak NAV and the largest drop from that peak.
- **Missing Days**: The system handles holidays/weekends by using the nearest available preceding NAV date when calculating rolling returns.

## 6. Failure Handling
- **API Failures**: Retries are handled via manual triggers and incremental sync logic.
- **Database**: Transactions are used for bulk NAV inserts to ensure atomicity.
- **Graceful Degradation**: If a fund has insufficient history (e.g., a 1-year-old fund), the 3Y/5Y/10Y analytics will simply not be generated.
