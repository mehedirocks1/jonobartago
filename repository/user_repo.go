package repository

import (
	"database/sql"
	"fmt"

	"jonobarta/models"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(u *models.User) error {
	query := `
		INSERT INTO users (name, email, password_hash, role, location_id, total_points)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`
	return r.db.QueryRow(query, u.Name, u.Email, u.PasswordHash, u.Role, u.LocationID, u.TotalPoints).
		Scan(&u.ID, &u.CreatedAt)
}

func (r *UserRepository) GetByEmail(email string) (*models.User, error) {
	query := `
		SELECT id, name, email, password_hash, role, location_id, total_points, status, created_at
		FROM users WHERE email = $1
	`
	var u models.User
	err := r.db.QueryRow(query, email).
		Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.LocationID, &u.TotalPoints, &u.Status, &u.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) GetByID(id int) (*models.User, error) {
	query := `
		SELECT id, name, email, password_hash, role, location_id, total_points, status, created_at
		FROM users WHERE id = $1
	`
	var u models.User
	err := r.db.QueryRow(query, id).
		Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.LocationID, &u.TotalPoints, &u.Status, &u.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) AddPoints(tx *sql.Tx, userID int, points int, articleID *int, reason string) error {
	// 1. Insert Ledger Entry
	ledgerQuery := `
		INSERT INTO gamification_ledgers (user_id, article_id, points, reason)
		VALUES ($1, $2, $3, $4)
	`
	if tx != nil {
		_, err := tx.Exec(ledgerQuery, userID, articleID, points, reason)
		if err != nil {
			return fmt.Errorf("ledger insert failed: %w", err)
		}

		userUpdateQuery := `UPDATE users SET total_points = total_points + $1 WHERE id = $2`
		_, err = tx.Exec(userUpdateQuery, points, userID)
		if err != nil {
			return fmt.Errorf("user score update failed: %w", err)
		}
	} else {
		_, err := r.db.Exec(ledgerQuery, userID, articleID, points, reason)
		if err != nil {
			return fmt.Errorf("ledger insert failed: %w", err)
		}

		userUpdateQuery := `UPDATE users SET total_points = total_points + $1 WHERE id = $2`
		_, err = r.db.Exec(userUpdateQuery, points, userID)
		if err != nil {
			return fmt.Errorf("user score update failed: %w", err)
		}
	}

	return nil
}

func (r *UserRepository) GetLeaderboard(limit int) ([]models.LeaderboardEntry, error) {
	query := `
		SELECT u.id, u.name, u.total_points, u.location_id, COALESCE(l.name, '') as location_name
		FROM users u
		LEFT JOIN locations l ON u.location_id = l.id
		ORDER BY u.total_points DESC, u.id ASC
		LIMIT $1
	`
	rows, err := r.db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []models.LeaderboardEntry
	rank := 1
	for rows.Next() {
		var e models.LeaderboardEntry
		e.Rank = rank
		if err := rows.Scan(&e.UserID, &e.Name, &e.TotalPoints, &e.LocationID, &e.LocationName); err != nil {
			return nil, err
		}
		entries = append(entries, e)
		rank++
	}

	return entries, nil
}

func (r *UserRepository) GetAll() ([]models.User, error) {
	query := `
		SELECT id, name, email, password_hash, role, location_id, total_points, status, created_at
		FROM users ORDER BY id ASC
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.LocationID, &u.TotalPoints, &u.Status, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func (r *UserRepository) UpdateRole(userID int, role models.UserRole) error {
	_, err := r.db.Exec("UPDATE users SET role = $1 WHERE id = $2", role, userID)
	return err
}

func (r *UserRepository) UpdateStatus(userID int, status string) error {
	_, err := r.db.Exec("UPDATE users SET status = $1 WHERE id = $2", status, userID)
	return err
}

func (r *UserRepository) Delete(userID int) error {
	_, err := r.db.Exec("DELETE FROM users WHERE id = $1", userID)
	return err
}

func (r *UserRepository) GetUserLedger(userID int) ([]models.GamificationLedger, error) {
	query := `
		SELECT id, user_id, article_id, points, reason, created_at
		FROM gamification_ledgers
		WHERE user_id = $1
		ORDER BY created_at DESC
	`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ledgers []models.GamificationLedger
	for rows.Next() {
		var g models.GamificationLedger
		if err := rows.Scan(&g.ID, &g.UserID, &g.ArticleID, &g.Points, &g.Reason, &g.CreatedAt); err != nil {
			return nil, err
		}
		ledgers = append(ledgers, g)
	}
	return ledgers, nil
}

func (r *UserRepository) UpdateLocation(userID int, locationID *int) error {
	_, err := r.db.Exec("UPDATE users SET location_id = $1 WHERE id = $2", locationID, userID)
	return err
}




