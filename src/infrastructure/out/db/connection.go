package db

import (
	"database/sql"
	"errors"
	"fmt"
	"sync"

	_ "modernc.org/sqlite"
)

var singleton struct {
	once sync.Once
	db   *sql.DB
	err  error
	path string
}

// OpenSingleton establishes one database connection pool for the application.
func OpenSingleton(path string) (*sql.DB, error) {
	singleton.once.Do(func() {
		singleton.path = path
		singleton.db, singleton.err = Open(path)
	})
	if singleton.path != path {
		return nil, errors.New("la conexión singleton ya fue configurada con otra ruta")
	}
	return singleton.db, singleton.err
}

// Open is also available for isolated tests.
func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	// Serialize SQLite writes and subscription/registration transactions.
	db.SetMaxOpenConns(1)
	if _, err = db.Exec(`PRAGMA foreign_keys = ON; PRAGMA busy_timeout = 5000;`); err != nil {
		db.Close()
		return nil, err
	}
	if _, err = db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("crear esquema: %w", err)
	}
	if err = migrateAnonymousDocuments(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrar documentos: %w", err)
	}
	return db, nil
}

func migrateAnonymousDocuments(db *sql.DB) error {
	var hasPhone bool
	if err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM pragma_table_info('documents') WHERE name='contact_phone')`).Scan(&hasPhone); err != nil {
		return err
	}
	if hasPhone {
		return nil
	}
	if _, err := db.Exec(`PRAGMA foreign_keys=OFF`); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Serialize migrations before checking the schema again.
	if _, err := tx.Exec(`UPDATE documents SET id=id WHERE 0`); err != nil {
		return err
	}
	if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM pragma_table_info('documents') WHERE name='contact_phone')`).Scan(&hasPhone); err != nil {
		return err
	}
	if hasPhone {
		if err := tx.Commit(); err != nil {
			return err
		}
		_, err = db.Exec(`PRAGMA foreign_keys=ON`)
		return err
	}
	if _, err := tx.Exec(`
CREATE TABLE documents_new (
 id INTEGER PRIMARY KEY, number TEXT NOT NULL, type TEXT NOT NULL, owner_name TEXT NOT NULL,
 address TEXT NOT NULL, contact_phone TEXT NOT NULL DEFAULT '', reported_by INTEGER REFERENCES users(id), created_at INTEGER NOT NULL
);
INSERT INTO documents_new(id,number,type,owner_name,address,reported_by,created_at)
 SELECT id,number,type,owner_name,address,reported_by,created_at FROM documents;
DROP TABLE documents;
ALTER TABLE documents_new RENAME TO documents;
CREATE INDEX documents_number ON documents(number);
CREATE TABLE logs_new (
 id INTEGER PRIMARY KEY, user_id INTEGER REFERENCES users(id), document_number TEXT NOT NULL,
 document_id INTEGER REFERENCES documents(id), operation TEXT NOT NULL, created_at INTEGER NOT NULL
);
INSERT INTO logs_new SELECT id,user_id,document_number,document_id,operation,created_at FROM logs;
DROP TABLE logs;
ALTER TABLE logs_new RENAME TO logs;
`); err != nil {
		return err
	}
	var invalid bool
	if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM pragma_foreign_key_check)`).Scan(&invalid); err != nil {
		return err
	}
	if invalid {
		return errors.New("la base contiene referencias inválidas")
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	_, err = db.Exec(`PRAGMA foreign_keys=ON`)
	return err
}
