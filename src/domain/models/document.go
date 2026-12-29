package models

import (
	"errors"
	"time"
)

var ErrInvalidDocumentNumber = errors.New("Número obligatorio (máximo 200 caracteres)")

type Document struct {
	ID           int64
	Number       string
	Type         string
	OwnerName    string
	Address      string
	ContactPhone string
	ReportedBy   int64 // Zero denotes an anonymous report.
	CreatedAt    time.Time
}
