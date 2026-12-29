package tests

import (
	"context"
	"database/sql"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"perdimidocumento/src/domain/models"
	out "perdimidocumento/src/infrastructure/out/db"
)

func TestAnonymousDocumentRegistration(t *testing.T) {
	repo, server := setup(t)
	visitor, owner := client(t), client(t)
	login(t, owner, server.URL, "propietario")
	request(t, owner, "POST", server.URL+"/api/suscripciones", `{"numero":"001"}`, http.StatusOK, nil)
	request(t, visitor, "GET", server.URL+"/api/documentos?numero=001", "", http.StatusUnauthorized, nil)
	request(t, visitor, "POST", server.URL+"/api/documentos", `{"numero":"001","tipo":"","nombre_titular":"Ana","direccion":"Oficina"}`, http.StatusBadRequest, nil)
	request(t, visitor, "POST", server.URL+"/api/documentos", `{"numero":"001","tipo":"id","nombre_titular":"Ana","direccion":"Oficina","telefono_contacto":"`+strings.Repeat("1", 201)+`"}`, http.StatusBadRequest, nil)

	var created map[string]any
	request(t, visitor, "POST", server.URL+"/api/documentos", `{"numero":"001","tipo":"id","nombre_titular":"Ana","direccion":"Oficina","telefono_contacto":"  +57 123  "}`, http.StatusCreated, &created)
	if created["telefono_contacto"] != "+57 123" {
		t.Fatalf("teléfono: %#v", created)
	}
	var documents []map[string]any
	request(t, owner, "GET", server.URL+"/api/documentos?numero=001", "", http.StatusOK, &documents)
	if len(documents) != 1 || documents[0]["telefono_contacto"] != "+57 123" {
		t.Fatalf("búsqueda: %#v", documents)
	}
	var notifications []struct {
		Document map[string]any `json:"documento"`
	}
	request(t, owner, "GET", server.URL+"/api/notificaciones", "", http.StatusOK, &notifications)
	if len(notifications) != 1 || notifications[0].Document["telefono_contacto"] != "+57 123" {
		t.Fatalf("notificaciones: %#v", notifications)
	}
	created = nil
	request(t, visitor, "POST", server.URL+"/api/documentos", `{"numero":"002","tipo":"id","nombre_titular":"Ana","direccion":"Oficina"}`, http.StatusCreated, &created)
	if _, ok := created["telefono_contacto"]; ok {
		t.Fatalf("teléfono opcional presente: %#v", created)
	}
	var anonymousDocuments, anonymousLogs int
	if err := repo.DB.QueryRow(`SELECT COUNT(*) FROM documents WHERE reported_by IS NULL`).Scan(&anonymousDocuments); err != nil {
		t.Fatal(err)
	}
	if err := repo.DB.QueryRow(`SELECT COUNT(*) FROM logs WHERE user_id IS NULL`).Scan(&anonymousLogs); err != nil {
		t.Fatal(err)
	}
	if anonymousDocuments != 2 || anonymousLogs != 4 {
		t.Fatalf("documentos anónimos=%d, auditorías anónimas=%d", anonymousDocuments, anonymousLogs)
	}
	request(t, owner, "POST", server.URL+"/api/documentos", `{"numero":"003","tipo":"id","nombre_titular":"Ana","direccion":"Oficina","telefono_contacto":"555"}`, http.StatusCreated, nil)
	var authenticated int
	if err := repo.DB.QueryRow(`SELECT COUNT(*) FROM documents d JOIN users u ON d.reported_by=u.id WHERE d.number='003' AND d.contact_phone='555' AND u.username='propietario'`).Scan(&authenticated); err != nil || authenticated != 1 {
		t.Fatalf("registro autenticado: %d, error: %v", authenticated, err)
	}
}

func TestAnonymousRegistrationMigratesExistingDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	legacy, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = legacy.Exec(`
CREATE TABLE users (id INTEGER PRIMARY KEY, username TEXT NOT NULL UNIQUE, password_hash TEXT NOT NULL);
CREATE TABLE documents (id INTEGER PRIMARY KEY, number TEXT NOT NULL, type TEXT NOT NULL, owner_name TEXT NOT NULL, address TEXT NOT NULL, reported_by INTEGER NOT NULL REFERENCES users(id), created_at INTEGER NOT NULL);
CREATE TABLE logs (id INTEGER PRIMARY KEY, user_id INTEGER NOT NULL REFERENCES users(id), document_number TEXT NOT NULL, document_id INTEGER REFERENCES documents(id), operation TEXT NOT NULL, created_at INTEGER NOT NULL);
CREATE TABLE notifications (id INTEGER PRIMARY KEY, user_id INTEGER NOT NULL REFERENCES users(id), document_id INTEGER NOT NULL REFERENCES documents(id), created_at INTEGER NOT NULL, UNIQUE(user_id,document_id));
INSERT INTO users VALUES (1,'ana','hash');
INSERT INTO documents VALUES (1,'001','id','Ana','Oficina',1,100);
INSERT INTO logs VALUES (1,1,'001',1,'registro',100);
INSERT INTO notifications VALUES (1,1,1,100);
`)
	if err != nil {
		legacy.Close()
		t.Fatal(err)
	}
	if err := legacy.Close(); err != nil {
		t.Fatal(err)
	}
	db, err := out.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	repo := &out.SQLiteRepository{DB: db}
	notes, err := repo.FindNotificationsByUser(context.Background(), 1)
	if err != nil || len(notes) != 1 || notes[0].Document.Number != "001" || notes[0].Document.ContactPhone != "" {
		t.Fatalf("notificaciones anteriores: %+v, error: %v", notes, err)
	}
	doc := models.Document{Number: "002", Type: "id", OwnerName: "Ana", Address: "Oficina", ContactPhone: "123"}
	if _, err := repo.RegisterDocument(context.Background(), doc); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO notifications(user_id,document_id,created_at) VALUES(999,999,1)`); err == nil {
		t.Fatal("las claves foráneas deben seguir activas")
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = out.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM logs WHERE document_id=1 AND user_id=1`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("auditoría anterior: %d, error: %v", count, err)
	}
	var phone string
	if err := db.QueryRow(`SELECT contact_phone FROM documents WHERE number='002'`).Scan(&phone); err != nil || phone != "123" {
		t.Fatalf("teléfono persistido: %q, error: %v", phone, err)
	}
}
