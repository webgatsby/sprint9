package storage

import (
	"context"
	"database/sql"
	"fmt"
	"reports-service/internal/config"
	"reports-service/internal/models"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
)

type ClickHouseClient struct {
	conn clickhouse.Conn
}

func NewClickHouseClient(cfg config.ClickHouseConfig) *ClickHouseClient {
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)},
		Auth: clickhouse.Auth{
			Database: cfg.Database,
			Username: cfg.Username,
			Password: cfg.Password,
		},
	})
	if err != nil {
		panic(fmt.Sprintf("Failed to connect to ClickHouse: %v", err))
	}

	return &ClickHouseClient{conn: conn}
}

func (c *ClickHouseClient) GetUserReport(ctx context.Context, userID int) (*models.UserReport, error) {
	// Сначала получаем данные пользователя
	userQuery := `SELECT name, email FROM dim_customers WHERE id = ?`
	fmt.Printf("Executing user query for userID %d: %s\n", userID, userQuery)
	userRow := c.conn.QueryRow(ctx, userQuery, userID)

	var username, email string
	userErr := userRow.Scan(&username, &email)
	if userErr != nil {
		fmt.Printf("Error getting user info for userID %d: %v\n", userID, userErr)
		username = ""
		email = ""
	} else {
		fmt.Printf("Found user info for userID %d: name=%s, email=%s\n", userID, username, email)
	}

	// Затем получаем данные отчета
	reportQuery := `
		SELECT 
			user_id,
			session_count as total_sessions,
			total_signals,
			avg_duration * session_count as total_usage_time,
			avg_duration as average_session_time,
			muscle_groups,
			avg_accuracy,
			report_date as last_activity
		FROM bionicpro.user_reports_realtime 
		WHERE user_id = ?
		ORDER BY report_date DESC
		LIMIT 1
	`

	fmt.Printf("Executing report query for userID %d: %s\n", userID, reportQuery)
	row := c.conn.QueryRow(ctx, reportQuery, userID)

	var report models.UserReport
	report.Username = username
	report.Email = email

	err := row.Scan(
		&report.UserID,
		&report.TotalSessions,
		&report.TotalSignals,
		&report.TotalUsageTime,
		&report.AverageSessionTime,
		&report.MuscleGroups,
		&report.AverageAccuracy,
		&report.LastActivity,
	)

	if err != nil {
		fmt.Printf("Error scanning row for userID %d: %v\n", userID, err)
		if err == sql.ErrNoRows {
			fmt.Printf("No rows found for userID %d\n", userID)
		}
		return &models.UserReport{
			UserID:            uint32(userID),
			Username:          username,
			Email:             email,
			HasData:           false,
			Message:           "Данные отчёта пока отсутствуют",
			ReportGeneratedAt: time.Now(),
		}, nil
	}

	report.ReportGeneratedAt = time.Now()
	report.HasData = true

	return &report, nil
}

func (c *ClickHouseClient) GetReportSummary(ctx context.Context) (*models.ReportSummary, error) {
	query := `
		SELECT 
			COUNT(DISTINCT user_id) as total_users,
			COUNT(DISTINCT CASE WHEN last_activity > now() - INTERVAL 30 DAY THEN user_id END) as active_users,
			SUM(total_sessions) as total_sessions,
			AVG(total_usage_time) as average_usage
		FROM default.report_patient_activity_mart
	`

	row := c.conn.QueryRow(ctx, query)

	var summary models.ReportSummary
	err := row.Scan(
		&summary.TotalUsers,
		&summary.ActiveUsers,
		&summary.TotalSessions,
		&summary.AverageUsage,
	)

	if err != nil {
		return nil, err
	}

	return &summary, nil
}
