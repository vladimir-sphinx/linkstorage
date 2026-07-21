package repository

import (
	"database/sql"
	"fmt"
	"linkstorage/internal/config"
	"time"

	_ "github.com/lib/pq"

	"linkstorage/internal/models"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(cfg config.PostgreSQL) (*PostgresRepository, error) {
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &PostgresRepository{db: db}, nil
}

func (r *PostgresRepository) Create(link *models.Link) error {
	query := `
		INSERT INTO links (short_code, original_url, created_at, visits)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	link.CreatedAt = time.Now()
	link.Visits = 0

	err := r.db.QueryRow(
		query,
		link.ShortCode,
		link.OriginalURL,
		link.CreatedAt,
		link.Visits,
	).Scan(&link.ID)

	if err != nil {
		return fmt.Errorf("failed to create link: %w", err)
	}

	return nil
}

func (r *PostgresRepository) FindByShortCode(shortCode string) (*models.Link, error) {
	if shortCode == "" {
		return nil, fmt.Errorf("invalid short code")
	}

	query := `
		SELECT id, short_code, original_url, created_at, visits
		FROM links
		WHERE short_code = $1
	`

	link := &models.Link{}
	err := r.db.QueryRow(query, shortCode).Scan(
		&link.ID,
		&link.ShortCode,
		&link.OriginalURL,
		&link.CreatedAt,
		&link.Visits,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find link: %w", err)
	}

	return link, nil
}

func (r *PostgresRepository) FindAll(limit, offset int) ([]*models.Link, error) {
	query := `
		SELECT id, short_code, original_url, created_at, visits
		FROM links
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query links: %w", err)
	}
	defer rows.Close()

	var links []*models.Link
	for rows.Next() {
		link := &models.Link{}
		err := rows.Scan(
			&link.ID,
			&link.ShortCode,
			&link.OriginalURL,
			&link.CreatedAt,
			&link.Visits,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan link: %w", err)
		}
		links = append(links, link)
	}

	return links, nil
}

func (r *PostgresRepository) Delete(shortCode string) error {
	query := `DELETE FROM links WHERE short_code = $1`
	result, err := r.db.Exec(query, shortCode)
	if err != nil {
		return fmt.Errorf("failed to delete link: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("link with short_code %s not found", shortCode)
	}

	return nil
}

func (r *PostgresRepository) IncrementVisits(shortCode string) error {
	query := `
		UPDATE links 
		SET visits = visits + 1 
		WHERE short_code = $1
	`

	result, err := r.db.Exec(query, shortCode)
	if err != nil {
		return fmt.Errorf("failed to increment visits: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("link with short_code %s not found", shortCode)
	}

	return nil
}

func (r *PostgresRepository) Count() (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM links").Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count links: %w", err)
	}
	return count, nil
}

func (r *PostgresRepository) Close() error {
	return r.db.Close()
}
