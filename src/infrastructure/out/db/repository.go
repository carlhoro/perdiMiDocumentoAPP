package db

import (
	"database/sql"

	"perdimidocumento/src/domain/ports"
)

type SQLiteRepository struct{ DB *sql.DB }

var (
	_ ports.IUserRepository           = (*SQLiteRepository)(nil)
	_ ports.ISessionRepository        = (*SQLiteRepository)(nil)
	_ ports.IDocumentRepository       = (*SQLiteRepository)(nil)
	_ ports.IDocumentRejectionAuditor = (*SQLiteRepository)(nil)
	_ ports.IDocumentSearchRepository = (*SQLiteRepository)(nil)
	_ ports.ISubscriptionRepository   = (*SQLiteRepository)(nil)
	_ ports.INotificationRepository   = (*SQLiteRepository)(nil)
)
