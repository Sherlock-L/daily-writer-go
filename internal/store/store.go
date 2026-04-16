package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

var (
	ErrNotFound = errors.New("diary not found")
)

const schema = `
CREATE TABLE IF NOT EXISTS diary (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	title TEXT NOT NULL,
	mood TEXT NOT NULL DEFAULT '平常',
	weather TEXT NOT NULL DEFAULT '平常',
	location TEXT NOT NULL DEFAULT '',
	content TEXT NOT NULL,
	create_time TEXT NOT NULL DEFAULT (datetime('now', 'localtime')),
	update_time TEXT NOT NULL DEFAULT (datetime('now', 'localtime')),
	is_deleted INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_diary_create_time ON diary(create_time DESC);
CREATE INDEX IF NOT EXISTS idx_diary_deleted ON diary(is_deleted);
`

type Diary struct {
	ID          int64 `json:"id"`
	Title       string `json:"title"`
	Mood        string `json:"mood"`
	Weather     string `json:"weather"`
	Location    string `json:"location"`
	Content     string `json:"content"`
	CreateTime  string `json:"create_time"`
	UpdateTime  string `json:"update_time"`
	IsDeleted   int    `json:"-"`
}

type ListResult struct {
	Items   []Diary `json:"items"`
	Total   int     `json:"total"`
	Page    int     `json:"page"`
	PerPage int     `json:"per_page"`
	Pages   int     `json:"pages"`
}

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetConnMaxLifetime(time.Hour)
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) Create(ctx context.Context, title, content, mood, weather, location string) (*Diary, error) {
	now := time.Now().Format("2006-01-02 15:04:05")
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO diary (title, content, mood, weather, location, create_time, update_time, is_deleted)
		VALUES (?, ?, ?, ?, ?, ?, ?, 0)`,
		title, content, mood, weather, location, now, now)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.GetByID(ctx, id)
}

func (s *Store) GetByID(ctx context.Context, id int64) (*Diary, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, title, mood, weather, location, content, create_time, update_time, is_deleted
		FROM diary WHERE id = ? AND is_deleted = 0`, id)
	var d Diary
	if err := row.Scan(&d.ID, &d.Title, &d.Mood, &d.Weather, &d.Location, &d.Content, &d.CreateTime, &d.UpdateTime, &d.IsDeleted); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &d, nil
}

type ListParams struct {
	Page      int
	PerPage   int
	Search    string
	StartDate string
	EndDate   string
}

func (s *Store) List(ctx context.Context, p ListParams) (*ListResult, error) {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PerPage < 1 {
		p.PerPage = 10
	}
	if p.PerPage > 100 {
		p.PerPage = 100
	}

	base := `FROM diary WHERE is_deleted = 0`
	args := []any{}
	if p.Search != "" {
		base += ` AND (title LIKE ? OR content LIKE ?)`
		q := "%" + p.Search + "%"
		args = append(args, q, q)
	}
	if p.StartDate != "" {
		base += ` AND create_time >= ?`
		args = append(args, p.StartDate)
	}
	if p.EndDate != "" {
		base += ` AND create_time <= ?`
		args = append(args, p.EndDate+" 23:59:59")
	}

	var total int
	countSQL := "SELECT COUNT(*) " + base
	if err := s.db.QueryRowContext(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, err
	}

	offset := (p.Page - 1) * p.PerPage
	dataSQL := `SELECT id, title, mood, weather, location, content, create_time, update_time, is_deleted ` + base +
		` ORDER BY create_time DESC LIMIT ? OFFSET ?`
	dataArgs := append(append([]any{}, args...), p.PerPage, offset)

	rows, err := s.db.QueryContext(ctx, dataSQL, dataArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Diary, 0)
	for rows.Next() {
		var d Diary
		if err := rows.Scan(&d.ID, &d.Title, &d.Mood, &d.Weather, &d.Location, &d.Content, &d.CreateTime, &d.UpdateTime, &d.IsDeleted); err != nil {
			return nil, err
		}
		items = append(items, d)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	pages := 0
	if total > 0 {
		pages = (total + p.PerPage - 1) / p.PerPage
	}

	return &ListResult{
		Items:   items,
		Total:   total,
		Page:    p.Page,
		PerPage: p.PerPage,
		Pages:   pages,
	}, nil
}

func (s *Store) Update(ctx context.Context, id int64, title, content *string, mood, weather, location *string) (*Diary, error) {
	existing, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	t := existing.Title
	if title != nil {
		t = *title
	}
	c := existing.Content
	if content != nil {
		c = *content
	}
	m := existing.Mood
	if mood != nil {
		m = *mood
	}
	w := existing.Weather
	if weather != nil {
		w = *weather
	}
	loc := existing.Location
	if location != nil {
		loc = *location
	}
	now := time.Now().Format("2006-01-02 15:04:05")

	res, err := s.db.ExecContext(ctx, `
		UPDATE diary SET title=?, content=?, mood=?, weather=?, location=?, update_time=?
		WHERE id=? AND is_deleted=0`,
		t, c, m, w, loc, now, id)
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
	return s.GetByID(ctx, id)
}

func (s *Store) SoftDelete(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `UPDATE diary SET is_deleted=1 WHERE id=? AND is_deleted=0`, id)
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
