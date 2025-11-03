-- Note: Log cleanup is handled by the Go application
-- The cleanup runs automatically every 24 hours
-- Default retention: 30 days (configurable via LOG_RETENTION_DAYS environment variable)
-- 
-- Example: Set retention to 7 days
-- LOG_RETENTION_DAYS=7 ./server
--
-- The cleanup deletes all logs older than the retention period
-- This helps prevent database bloat over time

