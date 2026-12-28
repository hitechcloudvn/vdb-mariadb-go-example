// Package notes stores notes in MariaDB and serves them over HTTP.
package notes

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// Note is one row of the notes table.
type Note struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Body      *string   `json:"body"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

// ErrNotFound is returned when a note does not exist.
var ErrNotFound = errors.New("note not found")

// ValidationError describes invalid input.
type ValidationError struct{ Msg string }

func (e ValidationError) Error() string { return e.Msg }

// Store runs queries with a per-query timeout.
type Store struct {
	DB      *sql.DB
	Timeout time.Duration
}

var nonWord = regexp.MustCompile(`[^\p{L}\p{N}\s]+`)

// SearchTerms keeps letters, digits and single spaces, so user input cannot use full-text
// operators.
func SearchTerms(q string) string {
	terms := strings.Join(strings.Fields(nonWord.ReplaceAllString(q, " ")), " ")
	if utf8.RuneCountInString(terms) > 200 {
		terms = string([]rune(terms)[:200])
	}
	return terms
}

// Validate trims and checks a new note.
func Validate(title string, body *string) (string, *string, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return "", nil, ValidationError{"title is required"}
	}
	if utf8.RuneCountInString(title) > 200 {
		return "", nil, ValidationError{"title is longer than 200 characters"}
	}
	if body != nil {
		b := strings.TrimSpace(*body)
		if b == "" {
			body = nil
		} else if utf8.RuneCountInString(b) > 10000 {
			return "", nil, ValidationError{"body is too long"}
		} else {
			body = &b
		}
	}
	return title, body, nil
}

const columns = "id, title, body, done, created_at"

func scan(rows interface{ Scan(...any) error }) (Note, error) {
	var n Note
	var body sql.NullString
	if err := rows.Scan(&n.ID, &n.Title, &body, &n.Done, &n.CreatedAt); err != nil {
		return n, err
	}
	if body.Valid {
		n.Body = &body.String
	}
	return n, nil
}

// List returns notes, or full-text matches when q has words. The column collation
// utf8mb4_uca1400_vietnamese_ai_ci ignores tone marks and case ("ha nôi" finds "Hà Nội") but
// keeps ă â đ ê ô ơ ư as separate letters ("pho" does not find "phở").
func (s Store) List(ctx context.Context, q string, limit int) ([]Note, error) {
	ctx, cancel := context.WithTimeout(ctx, s.Timeout)
	defer cancel()

	terms := SearchTerms(q)
	var rows *sql.Rows
	var err error
	if terms == "" {
		rows, err = s.DB.QueryContext(ctx, "SELECT "+columns+" FROM notes ORDER BY done, id DESC LIMIT ?", limit)
	} else {
		rows, err = s.DB.QueryContext(ctx, "SELECT "+columns+` FROM notes
			WHERE MATCH (title, body) AGAINST (? IN NATURAL LANGUAGE MODE)
			ORDER BY MATCH (title, body) AGAINST (? IN NATURAL LANGUAGE MODE) DESC, id DESC
			LIMIT ?`, terms, terms, limit)
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	notes := []Note{}
	for rows.Next() {
		n, err := scan(rows)
		if err != nil {
			return nil, err
		}
		notes = append(notes, n)
	}
	return notes, rows.Err()
}

// Get returns one note.
func (s Store) Get(ctx context.Context, id int64) (Note, error) {
	ctx, cancel := context.WithTimeout(ctx, s.Timeout)
	defer cancel()
	n, err := scan(s.DB.QueryRowContext(ctx, "SELECT "+columns+" FROM notes WHERE id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return n, ErrNotFound
	}
	return n, err
}

// Create inserts a note and returns it as stored.
func (s Store) Create(ctx context.Context, title string, body *string) (Note, error) {
	title, body, err := Validate(title, body)
	if err != nil {
		return Note{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, s.Timeout)
	defer cancel()
	res, err := s.DB.ExecContext(ctx, "INSERT INTO notes (title, body) VALUES (?, ?)", title, body)
	if err != nil {
		return Note{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Note{}, err
	}
	return s.Get(ctx, id)
}

// SetDone marks a note done or not done.
func (s Store) SetDone(ctx context.Context, id int64, done bool) (Note, error) {
	ctx, cancel := context.WithTimeout(ctx, s.Timeout)
	defer cancel()
	res, err := s.DB.ExecContext(ctx, "UPDATE notes SET done = ? WHERE id = ?", done, id)
	if err != nil {
		return Note{}, err
	}
	if _, err := res.RowsAffected(); err != nil {
		return Note{}, err
	}
	// RowsAffected is 0 both for a missing row and for an unchanged one; Get tells them apart.
	return s.Get(ctx, id)
}
