package db

import (
	"database/sql"

	"perdimidocumento/src/domain/ports"
)

type SQLiteRepository struct{ DB *sql.DB }

var (
	_ ports.UserRepository           = (*SQLiteRepository)(nil)
	_ ports.SessionRepository        = (*SQLiteRepository)(nil)
	_ ports.DocumentRepository       = (*SQLiteRepository)(nil)
	_ ports.DocumentSearchRepository = (*SQLiteRepository)(nil)
	_ ports.SubscriptionRepository   = (*SQLiteRepository)(nil)
	_ ports.NotificationRepository   = (*SQLiteRepository)(nil)
)
