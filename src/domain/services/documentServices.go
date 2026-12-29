package services

import (
	"context"

	"perdimidocumento/src/domain/models"
	"perdimidocumento/src/domain/ports"
)

type DocumentRegistrationService struct {
	Repository ports.IDocumentRepository
	Factory    models.DocumentFactory
}

func (s DocumentRegistrationService) Register(ctx context.Context, userID int64, number, documentType, ownerName, address, contactPhone string) (models.Document, error) {
	doc, err := s.Factory.Create(number, documentType, ownerName, address, userID, contactPhone)
	if err != nil {
		return models.Document{}, err
	}
	return s.Repository.RegisterDocument(ctx, doc)
}

type DocumentSearchService struct {
	Repository ports.IDocumentSearchRepository
}

func (s DocumentSearchService) Search(ctx context.Context, number string) ([]models.Document, error) {
	return s.Repository.SearchDocuments(ctx, number)
}
