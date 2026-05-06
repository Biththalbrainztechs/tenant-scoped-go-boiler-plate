package sessionstore

import (
	"fmt"
	"strings"

	"github.com/BrainzTechs/venue_management_go_backend/internal/adapter/config"
	"github.com/BrainzTechs/venue_management_go_backend/internal/adapter/sessionstore/memory"
	"github.com/BrainzTechs/venue_management_go_backend/internal/adapter/sessionstore/redis"
	"github.com/BrainzTechs/venue_management_go_backend/internal/core/port"
)

func New(cfg *config.Session) (port.SessionStore, error) {
	if cfg == nil {
		return nil, fmt.Errorf("session configuration is missing")
	}

	driver := strings.ToLower(cfg.Driver)
	switch driver {
	case "redis":
		return redis.New(cfg)
	case "memory", "":
		return memory.New(cfg)
	default:
		return nil, fmt.Errorf("unsupported session driver: %s", cfg.Driver)
	}
}
