package ports

import (
	"context"

	"perdimidocumento/src/domain/models"
)

type DocumentRepository interface {
	RegisterDocument(context.Context, models.Document) (models.Document, error)
	LogRejectedDocument(context.Context, int64, string) error
}

type DocumentSearchRepository interface {
	SearchDocuments(context.Context, string) ([]models.Document, error)
}

type DocumentRegistrar interface {
	Register(context.Context, int64, string, string, string, string) (models.Document, error)
}

type DocumentSearcher interface {
	Search(context.Context, string) ([]models.Document, error)
}
