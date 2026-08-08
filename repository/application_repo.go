package repository

import (
	"database/sql"
	"fmt"
	"jonobarta/models"
)

type ApplicationRepository struct {
	db *sql.DB
}

func NewApplicationRepository(db *sql.DB) *ApplicationRepository {
	return &ApplicationRepository{db: db}
}

func (r *ApplicationRepository) Create(app *models.JournalistApplication) error {
	query := `
		INSERT INTO journalist_applications (full_name, email, phone, location_id, sample_title, experience_bio, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, 'pending_thana', NOW())
		RETURNING id, created_at
	`
	return r.db.QueryRow(query, app.FullName, app.Email, app.Phone, app.LocationID, app.SampleTitle, app.ExperienceBio).
		Scan(&app.ID, &app.CreatedAt)
}

func (r *ApplicationRepository) GetAll() ([]models.JournalistApplication, error) {
	query := `
		SELECT a.id, a.full_name, a.email, a.phone, a.location_id, COALESCE(l.name, '') as location_name,
		       a.sample_title, a.experience_bio, a.status,
		       COALESCE(a.rejection_reason, '') as rejection_reason,
		       COALESCE(a.rejected_by_name, '') as rejected_by_name,
		       COALESCE(a.thana_approved_by, '') as thana_approved_by,
		       COALESCE(a.district_approved_by, '') as district_approved_by,
		       COALESCE(a.division_approved_by, '') as division_approved_by,
		       COALESCE(a.admin_approved_by, '') as admin_approved_by,
		       a.created_at
		FROM journalist_applications a
		LEFT JOIN locations l ON a.location_id = l.id
		ORDER BY a.id DESC
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var apps []models.JournalistApplication
	for rows.Next() {
		var a models.JournalistApplication
		if err := rows.Scan(&a.ID, &a.FullName, &a.Email, &a.Phone, &a.LocationID, &a.LocationName,
			&a.SampleTitle, &a.ExperienceBio, &a.Status, &a.RejectionReason, &a.RejectedByName,
			&a.ThanaApprovedBy, &a.DistrictApprovedBy, &a.DivisionApprovedBy, &a.AdminApprovedBy, &a.CreatedAt); err != nil {
			return nil, err
		}
		apps = append(apps, a)
	}
	return apps, nil
}

func (r *ApplicationRepository) GetByID(id int) (*models.JournalistApplication, error) {
	query := `
		SELECT a.id, a.full_name, a.email, a.phone, a.location_id, COALESCE(l.name, '') as location_name,
		       a.sample_title, a.experience_bio, a.status,
		       COALESCE(a.rejection_reason, '') as rejection_reason,
		       COALESCE(a.rejected_by_name, '') as rejected_by_name,
		       COALESCE(a.thana_approved_by, '') as thana_approved_by,
		       COALESCE(a.district_approved_by, '') as district_approved_by,
		       COALESCE(a.division_approved_by, '') as division_approved_by,
		       COALESCE(a.admin_approved_by, '') as admin_approved_by,
		       a.created_at
		FROM journalist_applications a
		LEFT JOIN locations l ON a.location_id = l.id
		WHERE a.id = $1
	`
	var a models.JournalistApplication
	err := r.db.QueryRow(query, id).
		Scan(&a.ID, &a.FullName, &a.Email, &a.Phone, &a.LocationID, &a.LocationName,
			&a.SampleTitle, &a.ExperienceBio, &a.Status, &a.RejectionReason, &a.RejectedByName,
			&a.ThanaApprovedBy, &a.DistrictApprovedBy, &a.DivisionApprovedBy, &a.AdminApprovedBy, &a.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &a, nil
}

func (r *ApplicationRepository) ApproveStage(id int, nextStatus, managerName, stageField string) error {
	query := fmt.Sprintf("UPDATE journalist_applications SET status = $1, %s = $2 WHERE id = $3", stageField)
	_, err := r.db.Exec(query, nextStatus, managerName, id)
	return err
}

func (r *ApplicationRepository) RejectWithReason(id int, reason, managerName string) error {
	query := `
		UPDATE journalist_applications
		SET status = 'rejected', rejection_reason = $1, rejected_by_name = $2
		WHERE id = $3
	`
	_, err := r.db.Exec(query, reason, managerName, id)
	return err
}
