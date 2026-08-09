package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"jonobarta/models"
)

type ArticleRepository struct {
	db *sql.DB
}

func NewArticleRepository(db *sql.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

func (r *ArticleRepository) Create(a *models.Article) error {
	tagsJSON, _ := json.Marshal(a.Tags)
	if tagsJSON == nil {
		tagsJSON = []byte("[]")
	}

	query := `
		INSERT INTO articles (title, headline, sub_headline, content, status, author_id, location_id, category_id, seo_title, seo_description, slug, thumbnail_url, tags, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	return r.db.QueryRow(query, a.Title, a.Headline, a.SubHeadline, a.Content, a.Status, a.AuthorID, a.LocationID, a.CategoryID, a.SeoTitle, a.SeoDescription, a.Slug, a.ThumbnailUrl, tagsJSON).
		Scan(&a.ID, &a.CreatedAt, &a.UpdatedAt)
}

func (r *ArticleRepository) Update(a *models.Article) error {
	tagsJSON, _ := json.Marshal(a.Tags)
	if tagsJSON == nil {
		tagsJSON = []byte("[]")
	}

	query := `
		UPDATE articles SET title=$1, headline=$2, sub_headline=$3, content=$4, category_id=$5, seo_title=$6, seo_description=$7, slug=$8, thumbnail_url=$9, tags=$10, updated_at=NOW()
		WHERE id=$11
	`
	_, err := r.db.Exec(query, a.Title, a.Headline, a.SubHeadline, a.Content, a.CategoryID, a.SeoTitle, a.SeoDescription, a.Slug, a.ThumbnailUrl, tagsJSON, a.ID)
	return err
}

func scanArticle(scanFn func(dest ...interface{}) error, a *models.Article) error {
	var tagsJSON []byte
	err := scanFn(&a.ID, &a.Title, &a.Headline, &a.SubHeadline, &a.Content, &a.Status, &a.AuthorID, &a.AuthorName,
		&a.LocationID, &a.LocationName, &a.CategoryID, &a.CategoryName, &a.SeoTitle, &a.SeoDescription, &a.Slug, &a.ThumbnailUrl, &tagsJSON, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return err
	}
	if len(tagsJSON) > 0 {
		_ = json.Unmarshal(tagsJSON, &a.Tags)
	}
	if a.Tags == nil {
		a.Tags = []string{}
	}
	return nil
}

func (r *ArticleRepository) GetByID(id int) (*models.Article, error) {
	query := `
		SELECT a.id, a.title, a.headline, a.sub_headline, a.content, a.status, a.author_id, u.name as author_name,
		       a.location_id, l.name as location_name, a.category_id, COALESCE(c.name, '') as category_name,
			   a.seo_title, a.seo_description, a.slug, a.thumbnail_url, a.tags,
		       a.created_at, a.updated_at
		FROM articles a
		JOIN users u ON a.author_id = u.id
		JOIN locations l ON a.location_id = l.id
		LEFT JOIN categories c ON a.category_id = c.id
		WHERE a.id = $1
	`
	var a models.Article
	err := scanArticle(r.db.QueryRow(query, id).Scan, &a)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &a, nil
}

func (r *ArticleRepository) GetPublished(limit, offset int) ([]models.Article, error) {
	query := `
		SELECT a.id, a.title, a.headline, a.sub_headline, a.content, a.status, a.author_id, u.name as author_name,
		       a.location_id, l.name as location_name, a.category_id, COALESCE(c.name, '') as category_name,
			   a.seo_title, a.seo_description, a.slug, a.thumbnail_url, a.tags,
		       a.created_at, a.updated_at
		FROM articles a
		JOIN users u ON a.author_id = u.id
		JOIN locations l ON a.location_id = l.id
		LEFT JOIN categories c ON a.category_id = c.id
		WHERE a.status = 'published'
		ORDER BY a.created_at DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var articles []models.Article
	for rows.Next() {
		var a models.Article
		if err := scanArticle(rows.Scan, &a); err != nil {
			return nil, err
		}
		articles = append(articles, a)
	}
	return articles, nil
}

func (r *ArticleRepository) GetPendingForManager(role models.UserRole, locationID *int) ([]models.Article, error) {
	var query string
	var args []interface{}

	baseSelect := `SELECT a.id, a.title, a.headline, a.sub_headline, a.content, a.status, a.author_id, u.name as author_name,
		       a.location_id, l.name as location_name, a.category_id, COALESCE(c.name, '') as category_name,
			   a.seo_title, a.seo_description, a.slug, a.thumbnail_url, a.tags,
		       a.created_at, a.updated_at
		FROM articles a
		JOIN users u ON a.author_id = u.id
		JOIN locations l ON a.location_id = l.id
		LEFT JOIN categories c ON a.category_id = c.id `

	if role == models.RoleThanaManager {
		query = baseSelect + `
			WHERE a.status = 'pending_thana' AND a.location_id = $1
			ORDER BY a.created_at ASC
		`
		args = append(args, locationID)
	} else if role == models.RoleDistrictManager {
		query = baseSelect + `
			WHERE a.status = 'pending_district'
			  AND (a.location_id = $1 OR a.location_id IN (SELECT id FROM locations WHERE parent_id = $1))
			ORDER BY a.created_at ASC
		`
		args = append(args, locationID)
	} else if role == models.RoleAdmin {
		query = baseSelect + `
			WHERE a.status IN ('pending_thana', 'pending_district', 'submitted')
			ORDER BY a.created_at ASC
		`
	} else {
		return []models.Article{}, nil
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var articles []models.Article
	for rows.Next() {
		var a models.Article
		if err := scanArticle(rows.Scan, &a); err != nil {
			return nil, err
		}
		articles = append(articles, a)
	}
	return articles, nil
}

func (r *ArticleRepository) UpdateStatusWithAudit(articleID int, managerID int, fromStatus, toStatus models.ArticleStatus, note string) (*sql.Tx, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("begin transaction failed: %w", err)
	}

	// 1. Update Article
	artQuery := `UPDATE articles SET status = $1, updated_at = $2 WHERE id = $3 AND status = $4`
	res, err := tx.Exec(artQuery, toStatus, time.Now(), articleID, fromStatus)
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("article update failed: %w", err)
	}

	rowsAff, _ := res.RowsAffected()
	if rowsAff == 0 {
		tx.Rollback()
		return nil, fmt.Errorf("invalid transition state or article modified concurrently")
	}

	// 2. Insert Audit Log
	auditQuery := `
		INSERT INTO approval_logs (article_id, manager_id, from_status, to_status, action_note)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err = tx.Exec(auditQuery, articleID, managerID, fromStatus, toStatus, note)
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("audit log insert failed: %w", err)
	}

	return tx, nil
}

func (r *ArticleRepository) GetAuditLogs(articleID int) ([]models.ApprovalLog, error) {
	query := `
		SELECT l.id, l.article_id, l.manager_id, u.name as manager_name,
		       l.from_status, l.to_status, l.action_note, l.created_at
		FROM approval_logs l
		JOIN users u ON l.manager_id = u.id
		WHERE l.article_id = $1
		ORDER BY l.created_at ASC
	`
	rows, err := r.db.Query(query, articleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []models.ApprovalLog
	for rows.Next() {
		var log models.ApprovalLog
		if err := rows.Scan(&log.ID, &log.ArticleID, &log.ManagerID, &log.ManagerName,
			&log.FromStatus, &log.ToStatus, &log.ActionNote, &log.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	return logs, nil
}

func (r *ArticleRepository) GetByAuthorID(authorID int) ([]models.Article, error) {
	query := `
		SELECT a.id, a.title, a.headline, a.sub_headline, a.content, a.status, a.author_id, u.name as author_name,
		       a.location_id, l.name as location_name, a.category_id, COALESCE(c.name, '') as category_name,
			   a.seo_title, a.seo_description, a.slug, a.thumbnail_url, a.tags,
		       a.created_at, a.updated_at
		FROM articles a
		JOIN users u ON a.author_id = u.id
		JOIN locations l ON a.location_id = l.id
		LEFT JOIN categories c ON a.category_id = c.id
		WHERE a.author_id = $1
		ORDER BY a.updated_at DESC
	`
	rows, err := r.db.Query(query, authorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var articles []models.Article
	for rows.Next() {
		var a models.Article
		if err := scanArticle(rows.Scan, &a); err != nil {
			return nil, err
		}
		articles = append(articles, a)
	}
	return articles, nil
}

func (r *ArticleRepository) GetAllForAdmin() ([]models.Article, error) {
	query := `
		SELECT a.id, a.title, a.headline, a.sub_headline, a.content, a.status, a.author_id, u.name as author_name,
		       a.location_id, l.name as location_name, a.category_id, COALESCE(c.name, '') as category_name,
			   a.seo_title, a.seo_description, a.slug, a.thumbnail_url, a.tags,
		       a.created_at, a.updated_at
		FROM articles a
		JOIN users u ON a.author_id = u.id
		JOIN locations l ON a.location_id = l.id
		LEFT JOIN categories c ON a.category_id = c.id
		ORDER BY a.id DESC
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var articles []models.Article
	for rows.Next() {
		var a models.Article
		if err := scanArticle(rows.Scan, &a); err != nil {
			return nil, err
		}
		articles = append(articles, a)
	}
	return articles, nil
}

func (r *ArticleRepository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM articles WHERE id = $1", id)
	return err
}
