package services

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"jonobarta/database"
	"jonobarta/models"
	"jonobarta/repository"
)

type ArticleService struct {
	artRepo  *repository.ArticleRepository
	userRepo *repository.UserRepository
	redis    *database.RedisClient
}

func NewArticleService(artRepo *repository.ArticleRepository, userRepo *repository.UserRepository, redis *database.RedisClient) *ArticleService {
	return &ArticleService{
		artRepo:  artRepo,
		userRepo: userRepo,
		redis:    redis,
	}
}

func (s *ArticleService) CreateArticle(a *models.Article) error {
	a.Status = models.StatusDraft
	if a.Slug == "" && a.Headline != "" {
		a.Slug = strings.ToLower(strings.ReplaceAll(a.Headline, " ", "-"))
	} else if a.Slug == "" && a.Title != "" {
		a.Slug = strings.ToLower(strings.ReplaceAll(a.Title, " ", "-"))
	}
	return s.artRepo.Create(a)
}

func (s *ArticleService) UpdateArticle(a *models.Article) error {
	if a.Slug == "" && a.Headline != "" {
		a.Slug = strings.ToLower(strings.ReplaceAll(a.Headline, " ", "-"))
	} else if a.Slug == "" && a.Title != "" {
		a.Slug = strings.ToLower(strings.ReplaceAll(a.Title, " ", "-"))
	}
	return s.artRepo.Update(a)
}

func (s *ArticleService) SubmitDraft(articleID int, user *models.User) (*models.Article, error) {
	art, err := s.artRepo.GetByID(articleID)
	if err != nil || art == nil {
		return nil, fmt.Errorf("article not found")
	}

	if user.Role != models.RoleAdmin && art.AuthorID != user.ID {
		return nil, fmt.Errorf("forbidden: only author or admin can submit draft")
	}

	if art.Status != models.StatusDraft {
		return nil, fmt.Errorf("article is not in draft status (current: %s)", art.Status)
	}

	tx, err := s.artRepo.UpdateStatusWithAudit(articleID, user.ID, models.StatusDraft, models.StatusSubmitted, "Submitted for Review")
	if err != nil {
		return nil, err
	}
	tx.Commit()

	return s.artRepo.GetByID(articleID)
}

func (s *ArticleService) ApproveThana(articleID int, manager *models.User, note string) (*models.Article, error) {
	art, err := s.artRepo.GetByID(articleID)
	if err != nil || art == nil {
		return nil, fmt.Errorf("article not found")
	}

	if art.Status != models.StatusPendingThana {
		return nil, fmt.Errorf("invalid status for Thana approval: %s", art.Status)
	}

	if manager.Role != models.RoleAdmin && manager.Role != models.RoleThanaManager {
		return nil, fmt.Errorf("forbidden: role %s cannot approve at Thana level", manager.Role)
	}

	tx, err := s.artRepo.UpdateStatusWithAudit(articleID, manager.ID, models.StatusPendingThana, models.StatusPendingDistrict, note)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return s.artRepo.GetByID(articleID)
}

func (s *ArticleService) ApproveDistrict(articleID int, manager *models.User, note string) (*models.Article, error) {
	art, err := s.artRepo.GetByID(articleID)
	if err != nil || art == nil {
		return nil, fmt.Errorf("article not found")
	}

	if art.Status != models.StatusPendingDistrict {
		return nil, fmt.Errorf("invalid status for District approval: %s", art.Status)
	}

	if manager.Role != models.RoleAdmin && manager.Role != models.RoleDistrictManager {
		return nil, fmt.Errorf("forbidden: role %s cannot approve at District level", manager.Role)
	}

	tx, err := s.artRepo.UpdateStatusWithAudit(articleID, manager.ID, models.StatusPendingDistrict, models.StatusPublished, note)
	if err != nil {
		return nil, err
	}

	// Award +50 points to author for publishing
	err = s.userRepo.AddPoints(tx, art.AuthorID, 50, &art.ID, "Article Published Bonus")
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to award points: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	// Invalidate Redis Cache for public articles & leaderboard
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	s.redis.InvalidatePattern(ctx, "articles:*")
	s.redis.InvalidatePattern(ctx, "leaderboard:*")
	log.Println("[Redis] Invalidated article & leaderboard caches due to article publication")

	return s.artRepo.GetByID(articleID)
}

func (s *ArticleService) RejectArticle(articleID int, manager *models.User, note string) (*models.Article, error) {
	art, err := s.artRepo.GetByID(articleID)
	if err != nil || art == nil {
		return nil, fmt.Errorf("article not found")
	}

	if manager.Role != models.RoleAdmin && manager.Role != models.RoleThanaManager && manager.Role != models.RoleDistrictManager {
		return nil, fmt.Errorf("forbidden: role %s cannot reject articles", manager.Role)
	}

	tx, err := s.artRepo.UpdateStatusWithAudit(articleID, manager.ID, art.Status, models.StatusRejected, note)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return s.artRepo.GetByID(articleID)
}

func (s *ArticleService) GetPublishedArticles(limit, offset int) ([]models.Article, bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	cacheKey := fmt.Sprintf("articles:published:limit=%d:offset=%d", limit, offset)

	var cachedArticles []models.Article
	if s.redis.GetJSON(ctx, cacheKey, &cachedArticles) {
		return cachedArticles, true, nil // Cache Hit
	}

	articles, err := s.artRepo.GetPublished(limit, offset)
	if err != nil {
		return nil, false, err
	}

	// Cache in Redis for 10 minutes
	s.redis.SetJSON(ctx, cacheKey, articles, 10*time.Minute)
	return articles, false, nil // Cache Miss
}

func (s *ArticleService) GetPendingQueue(user *models.User) ([]models.Article, error) {
	return s.artRepo.GetPendingForManager(user.Role, user.LocationID)
}

func (s *ArticleService) GetAuditLogs(articleID int) ([]models.ApprovalLog, error) {
	return s.artRepo.GetAuditLogs(articleID)
}

func (s *ArticleService) GetArticlesByAuthor(authorID int) ([]models.Article, error) {
	return s.artRepo.GetByAuthorID(authorID)
}

func (s *ArticleService) FlushRedisCache() error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = s.redis.InvalidatePattern(ctx, "articles:*")
	_ = s.redis.InvalidatePattern(ctx, "leaderboard:*")
	log.Println("[Redis] Admin manually flushed all Redis caches.")
	return nil
}

func (s *ArticleService) GetAllArticlesForAdmin() ([]models.Article, error) {
	return s.artRepo.GetAllForAdmin()
}

func (s *ArticleService) DeleteArticle(id int) error {
	err := s.artRepo.Delete(id)
	if err == nil {
		s.FlushRedisCache()
	}
	return err
}

func (s *ArticleService) AdminOverridePublish(articleID int, adminUser *models.User) (*models.Article, error) {
	art, err := s.artRepo.GetByID(articleID)
	if err != nil || art == nil {
		return nil, fmt.Errorf("article not found")
	}

	oldStatus := art.Status
	note := "Directly published via Admin Override Desk"

	tx, err := s.artRepo.UpdateStatusWithAudit(art.ID, adminUser.ID, oldStatus, models.StatusPublished, note)
	if err != nil {
		return nil, err
	}

	// Award Points (+50)
	_ = s.userRepo.AddPoints(tx, art.AuthorID, 50, &art.ID, "Published article via Admin Override")

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	s.FlushRedisCache()

	art.Status = models.StatusPublished
	return art, nil
}

func (s *ArticleService) GetArticleByID(id int) (*models.Article, error) {
	return s.artRepo.GetByID(id)
}
