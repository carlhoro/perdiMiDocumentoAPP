package proxies

import (
	"context"
	"fmt"
	"strings"

	"perdimidocumento/src/domain/models"
	"perdimidocumento/src/domain/ports"
)

type DocumentRegistrationProxy struct {
	Subject ports.IDocumentRegistration
	Auditor ports.IDocumentRejectionAuditor
	Factory models.DocumentFactory
}

func (p DocumentRegistrationProxy) Register(ctx context.Context, userID int64, number, documentType, ownerName, address, contactPhone string) (models.Document, error) {
	doc, err := p.Factory.Create(number, documentType, ownerName, address, userID, contactPhone)
	if err != nil {
		// Limit untrusted input stored in the audit log.
		logNumber := []rune(strings.TrimSpace(number))
		if len(logNumber) > 200 {
			logNumber = logNumber[:200]
		}
		if logErr := p.Auditor.LogRejectedDocument(ctx, userID, string(logNumber)); logErr != nil {
			return models.Document{}, fmt.Errorf("no se pudo auditar el rechazo: %w", logErr)
		}
		return models.Document{}, err
	}
	return p.Subject.Register(ctx, doc.ReportedBy, doc.Number, doc.Type, doc.OwnerName, doc.Address, doc.ContactPhone)
}
