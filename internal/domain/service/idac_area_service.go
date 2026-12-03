package service

import (
	"context"

	"idac-himawari-bot/internal/config"
	"idac-himawari-bot/internal/domain/entity"
	"idac-himawari-bot/internal/domain/port"
)

type IDACAreaService struct {
	cfg config.Config
	// repos
	idacAreaMetadataRepo port.IDACAreaMetadataRepository
	// clients
	segaClient port.SegaIDACClient
}

func NewIDACAreaService(
	cfg config.Config,
	idacAreaMetadataRepo port.IDACAreaMetadataRepository,
	segaClient port.SegaIDACClient,
) port.IDACAreaService {
	return &IDACAreaService{
		cfg:                  cfg,
		idacAreaMetadataRepo: idacAreaMetadataRepo,
		segaClient:           segaClient,
	}
}

func (s *IDACAreaService) GetAreaMetadata(ctx context.Context) ([]entity.IDACAreaMetadata, error) {
	areaMetadata, err := s.idacAreaMetadataRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	return areaMetadata, nil
}
