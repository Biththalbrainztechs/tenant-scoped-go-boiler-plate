package service

import "github.com/Biththalbrainztechs/go_boiler_plate/internal/core/port"

type SeedService struct {
	repo port.SeedRepository
}

func NewSeedService(repo port.SeedRepository) *SeedService {
	return &SeedService{
		repo: repo,
	}
}
