package repository

import (
	"database/sql"
	"fmt"

	"jonobarta/models"
)

type LocationRepository struct {
	db *sql.DB
}

func NewLocationRepository(db *sql.DB) *LocationRepository {
	return &LocationRepository{db: db}
}

func (r *LocationRepository) GetAll() ([]models.Location, error) {
	rows, err := r.db.Query("SELECT id, name, type, parent_id, created_at FROM locations ORDER BY id ASC")
	if err != nil {
		return nil, fmt.Errorf("failed to fetch locations: %w", err)
	}
	defer rows.Close()

	var locations []models.Location
	for rows.Next() {
		var l models.Location
		if err := rows.Scan(&l.ID, &l.Name, &l.Type, &l.ParentID, &l.CreatedAt); err != nil {
			return nil, err
		}
		locations = append(locations, l)
	}
	return locations, nil
}

func (r *LocationRepository) GetByID(id int) (*models.Location, error) {
	var l models.Location
	err := r.db.QueryRow("SELECT id, name, type, parent_id, created_at FROM locations WHERE id = $1", id).
		Scan(&l.ID, &l.Name, &l.Type, &l.ParentID, &l.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &l, nil
}

func (r *LocationRepository) Create(l *models.Location) error {
	query := `
		INSERT INTO locations (name, type, parent_id)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`
	return r.db.QueryRow(query, l.Name, l.Type, l.ParentID).Scan(&l.ID, &l.CreatedAt)
}

