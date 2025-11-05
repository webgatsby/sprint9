package services

import (
	"context"
	"reports-service/internal/config"
	"reports-service/internal/models"
	"reports-service/internal/storage"
)

type ReportService struct {
	clickhouse *storage.ClickHouseClient
	s3         *storage.S3Client
	config     *config.Config
}

func NewReportService(clickhouse *storage.ClickHouseClient, s3 *storage.S3Client, cfg *config.Config) *ReportService {
	return &ReportService{
		clickhouse: clickhouse,
		s3:         s3,
		config:     cfg,
	}
}

func (s *ReportService) GetUserReport(ctx context.Context, userID int) (*models.UserReport, error) {
	exists, err := s.s3.ReportExists(ctx, userID)
	if err != nil {
		return nil, err
	}

	if exists {
		return s.s3.GetReport(ctx, userID)
	}

	report, err := s.clickhouse.GetUserReport(ctx, userID)
	if err != nil {
		return nil, err
	}

	if report.HasData {
		err = s.s3.StoreReport(ctx, userID, report)
		if err != nil {
			return nil, err
		}
	}

	return report, nil
}

func (s *ReportService) GenerateUserReport(ctx context.Context, userID int) (string, error) {
	exists, err := s.s3.ReportExists(ctx, userID)
	if err != nil {
		return "", err
	}

	if exists {
		return s.s3.GenerateCDNLink(userID, s.config.CDN.Host), nil
	}

	report, err := s.clickhouse.GetUserReport(ctx, userID)
	if err != nil {
		return "", err
	}

	if !report.HasData {
		return "", nil
	}

	err = s.s3.StoreReport(ctx, userID, report)
	if err != nil {
		return "", err
	}

	return s.s3.GenerateCDNLink(userID, s.config.CDN.Host), nil
}

func (s *ReportService) GetReportSummary(ctx context.Context) (*models.ReportSummary, error) {
	return s.clickhouse.GetReportSummary(ctx)
}
