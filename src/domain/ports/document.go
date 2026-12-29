package ports

import (
	"context"

	"perdimidocumento/src/domain/models"
)

type IDocumentRepository interface {
	RegisterDocument(context.Context, models.Document) (models.Document, error)
}

type IDocumentRejectionAuditor interface {
	LogRejectedDocument(context.Context, int64, string) error
}

type IDocumentSearchRepository interface {
	SearchDocuments(context.Context, string) ([]models.Document, error)
}

type IDocumentRegistration interface {
	Register(context.Context, int64, string, string, string, string, string) (models.Document, error)
}

type IDocumentSearcher interface {
	Search(context.Context, string) ([]models.Document, error)
}
