package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

var ErrNotFound = errors.New("note not found")

type Note struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS notes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			body TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`)
	return err
}

func (s *Store) List() ([]Note, error) {
	rows, err := s.db.Query(`SELECT id, title, body, created_at, updated_at FROM notes ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notes []Note
	for rows.Next() {
		n, err := scanNote(rows)
		if err != nil {
			return nil, err
		}
		notes = append(notes, n)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if notes == nil {
		notes = []Note{}
	}
	return notes, nil
}

func (s *Store) Create(title, body string) (*Note, error) {
	now := time.Now().UTC()
	created := now.Format(time.RFC3339Nano)
	res, err := s.db.Exec(
		`INSERT INTO notes (title, body, created_at, updated_at) VALUES (?, ?, ?, ?)`,
		title, body, created, created,
	)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.Get(id)
}

func (s *Store) Get(id int64) (*Note, error) {
	row := s.db.QueryRow(`SELECT id, title, body, created_at, updated_at FROM notes WHERE id = ?`, id)
	n, err := scanNoteRow(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &n, nil
}

func (s *Store) Update(id int64, title, body string) (*Note, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	res, err := s.db.Exec(
		`UPDATE notes SET title = ?, body = ?, updated_at = ? WHERE id = ?`,
		title, body, now, id,
	)
	if err != nil {
		return nil, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, ErrNotFound
	}
	return s.Get(id)
}

func (s *Store) Delete(id int64) error {
	res, err := s.db.Exec(`DELETE FROM notes WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func scanNote(rows *sql.Rows) (Note, error) {
	var n Note
	var created, updated string
	if err := rows.Scan(&n.ID, &n.Title, &n.Body, &created, &updated); err != nil {
		return Note{}, err
	}
	if err := parseTimestamps(&n, created, updated); err != nil {
		return Note{}, err
	}
	return n, nil
}

func scanNoteRow(row *sql.Row) (Note, error) {
	var n Note
	var created, updated string
	if err := row.Scan(&n.ID, &n.Title, &n.Body, &created, &updated); err != nil {
		return Note{}, err
	}
	if err := parseTimestamps(&n, created, updated); err != nil {
		return Note{}, err
	}
	return n, nil
}

func parseTimestamps(n *Note, created, updated string) error {
	var err error
	n.CreatedAt, err = time.Parse(time.RFC3339Nano, created)
	if err != nil {
		return fmt.Errorf("parse created_at: %w", err)
	}
	n.UpdatedAt, err = time.Parse(time.RFC3339Nano, updated)
	if err != nil {
		return fmt.Errorf("parse updated_at: %w", err)
	}
	return nil
}
