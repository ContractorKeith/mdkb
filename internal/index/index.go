package index

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

var ErrIndex = errors.New("index error")

type Index struct {
	db   *sql.DB
	Path string
}

func Error(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%w: %v", ErrIndex, err)
}

func Open(root string) (*Index, error) {
	path, err := CachePath(root)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, Error(err)
	}
	db, err := openCurrent(path)
	if err != nil {
		return nil, err
	}
	return &Index{db: db, Path: path}, nil
}

const schemaVersion = 1

func openCurrent(path string) (*sql.DB, error) {
	db, err := openSQLite(path)
	if err != nil {
		return nil, err
	}
	var version, objects int
	err = db.QueryRow("PRAGMA user_version").Scan(&version)
	if err == nil {
		err = db.QueryRow("SELECT count(*) FROM sqlite_master").Scan(&objects)
	}
	if err != nil {
		db.Close()
		return nil, &unreadableError{path, err}
	}
	if version != schemaVersion && objects > 0 {
		db.Close()
		if err := removeCache(path); err != nil {
			return nil, err
		}
		if db, err = openSQLite(path); err != nil {
			return nil, err
		}
	}
	if _, err := db.Exec(schema + fmt.Sprintf("PRAGMA user_version=%d;", schemaVersion)); err != nil {
		db.Close()
		return nil, &unreadableError{path, err}
	}
	return db, nil
}

func openSQLite(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, &unreadableError{path, err}
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("PRAGMA busy_timeout=5000"); err != nil {
		db.Close()
		return nil, &unreadableError{path, err}
	}
	return db, nil
}
func (i *Index) Close() error { return i.db.Close() }
func (i *Index) Count(ctx context.Context) (int, error) {
	var n int
	err := i.db.QueryRowContext(ctx, "SELECT count(*) FROM notes").Scan(&n)
	return n, Error(err)
}

const schema = `
CREATE TABLE IF NOT EXISTS embeddings(note_id TEXT, model TEXT, chunk INTEGER, dim INTEGER, vec BLOB, PRIMARY KEY(note_id,model,chunk));
CREATE TABLE IF NOT EXISTS embedding_state(note_id TEXT PRIMARY KEY, model TEXT, mtime INTEGER, size INTEGER);
CREATE TABLE IF NOT EXISTS notes (id TEXT PRIMARY KEY, path TEXT NOT NULL UNIQUE, title TEXT NOT NULL, aliases TEXT NOT NULL, tags TEXT NOT NULL, created TEXT NOT NULL, updated TEXT NOT NULL, mtime INTEGER NOT NULL, size INTEGER NOT NULL, body TEXT NOT NULL, problem TEXT NOT NULL DEFAULT '');
CREATE TABLE IF NOT EXISTS link_sources (note_id TEXT PRIMARY KEY);
CREATE TABLE IF NOT EXISTS links (from_id TEXT, target_raw TEXT, target_id TEXT NULL, kind TEXT, heading TEXT, alias TEXT, line INTEGER);
CREATE INDEX IF NOT EXISTS links_target ON links(target_id);
CREATE INDEX IF NOT EXISTS links_raw ON links(target_raw);
CREATE INDEX IF NOT EXISTS links_source ON links(from_id);
CREATE TABLE IF NOT EXISTS tags (note_id TEXT NOT NULL, name TEXT NOT NULL, PRIMARY KEY(note_id,name));
CREATE VIRTUAL TABLE IF NOT EXISTS notes_fts USING fts5(title, body, content='notes', content_rowid='rowid');
CREATE TRIGGER IF NOT EXISTS embedding_delete AFTER DELETE ON notes BEGIN DELETE FROM embeddings WHERE note_id=old.id; DELETE FROM embedding_state WHERE note_id=old.id; END;
CREATE TRIGGER IF NOT EXISTS embedding_update AFTER UPDATE ON notes WHEN old.mtime!=new.mtime OR old.size!=new.size BEGIN DELETE FROM embeddings WHERE note_id=old.id; DELETE FROM embedding_state WHERE note_id=old.id; END;
CREATE TRIGGER IF NOT EXISTS notes_ai AFTER INSERT ON notes BEGIN INSERT INTO notes_fts(rowid,title,body) VALUES(new.rowid,new.title,new.body); END;
CREATE TRIGGER IF NOT EXISTS notes_ad AFTER DELETE ON notes BEGIN INSERT INTO notes_fts(notes_fts,rowid,title,body) VALUES('delete',old.rowid,old.title,old.body); END;
CREATE TRIGGER IF NOT EXISTS notes_au AFTER UPDATE ON notes BEGIN INSERT INTO notes_fts(notes_fts,rowid,title,body) VALUES('delete',old.rowid,old.title,old.body); INSERT INTO notes_fts(rowid,title,body) VALUES(new.rowid,new.title,new.body); END;
`
