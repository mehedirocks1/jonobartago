package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"jonobarta/config"
	"jonobarta/middleware"
	"jonobarta/models"
	"jonobarta/repository"
	"jonobarta/services"

	"golang.org/x/crypto/bcrypt"
)

type APIHandler struct {
	cfg         *config.Config
	userRepo    *repository.UserRepository
	locRepo     *repository.LocationRepository
	catRepo     *repository.CategoryRepository
	appRepo     *repository.ApplicationRepository
	artService  *services.ArticleService
	leadService *services.LeaderboardService
}

func NewAPIHandler(cfg *config.Config, userRepo *repository.UserRepository, locRepo *repository.LocationRepository, catRepo *repository.CategoryRepository, appRepo *repository.ApplicationRepository, artService *services.ArticleService, leadService *services.LeaderboardService) *APIHandler {
	return &APIHandler{
		cfg:         cfg,
		userRepo:    userRepo,
		locRepo:     locRepo,
		catRepo:     catRepo,
		appRepo:     appRepo,
		artService:  artService,
		leadService: leadService,
	}
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}

// Health check
func (h *APIHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"service": "Jonobarta Go Core API",
	})
}

// Auth Handlers
func (h *APIHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Email == "" || req.Password == "" || req.Name == "" {
		respondError(w, http.StatusBadRequest, "Name, email, and password are required")
		return
	}

	existing, _ := h.userRepo.GetByEmail(req.Email)
	if existing != nil {
		respondError(w, http.StatusConflict, "User with this email already exists")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	role := req.Role
	if role == "" {
		role = models.RoleJournalist
	}

	user := &models.User{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: string(hash),
		Role:         role,
		LocationID:   req.LocationID,
		TotalPoints:  0,
	}

	if err := h.userRepo.Create(user); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to create user: "+err.Error())
		return
	}

	token, err := middleware.GenerateToken(user, h.cfg.JWTSecret)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to generate token")
		return
	}

	respondJSON(w, http.StatusCreated, models.AuthResponse{
		Token: token,
		User:  *user,
	})
}

func (h *APIHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	user, err := h.userRepo.GetByEmail(req.Email)
	if err != nil || user == nil {
		respondError(w, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		respondError(w, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	token, err := middleware.GenerateToken(user, h.cfg.JWTSecret)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to generate token")
		return
	}

	respondJSON(w, http.StatusOK, models.AuthResponse{
		Token: token,
		User:  *user,
	})
}

// Location Handlers
func (h *APIHandler) GetLocations(w http.ResponseWriter, r *http.Request) {
	locs, err := h.locRepo.GetAll()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, locs)
}

// Article & State Machine Handlers
func (h *APIHandler) CreateArticle(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req models.CreateArticleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.LocationID == 0 && user.LocationID != nil {
		req.LocationID = *user.LocationID
	}
	if req.LocationID == 0 {
		req.LocationID = 1 // Default to National / Dhaka Location ID
	}

	if req.Title == "" || req.Content == "" {
		respondError(w, http.StatusBadRequest, "Title and content are required")
		return
	}

	article := &models.Article{
		Title:          req.Title,
		Headline:       req.Headline,
		SubHeadline:    req.SubHeadline,
		Content:        req.Content,
		AuthorID:       user.ID,
		LocationID:     req.LocationID,
		CategoryID:     req.CategoryID,
		SeoTitle:       req.SeoTitle,
		SeoDescription: req.SeoDescription,
		ThumbnailUrl:   req.ThumbnailUrl,
		Tags:           req.Tags,
	}

	if err := h.artService.CreateArticle(article); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to create article: "+err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, article)
}

func (h *APIHandler) UpdateArticle(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 4 {
		respondError(w, http.StatusBadRequest, "Invalid article ID")
		return
	}
	id, err := strconv.Atoi(parts[len(parts)-1])
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid article ID format")
		return
	}

	var req models.CreateArticleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	existing, err := h.artService.GetArticleByID(id)
	if err != nil || existing == nil {
		respondError(w, http.StatusNotFound, "Article not found")
		return
	}

	if req.Title != "" {
		existing.Title = req.Title
	}
	if req.Headline != "" {
		existing.Headline = req.Headline
	}
	if req.SubHeadline != "" {
		existing.SubHeadline = req.SubHeadline
	}
	if req.Content != "" {
		existing.Content = req.Content
	}
	if req.CategoryID != nil {
		existing.CategoryID = req.CategoryID
	}
	if req.LocationID != 0 {
		existing.LocationID = req.LocationID
	}
	if req.SeoTitle != "" {
		existing.SeoTitle = req.SeoTitle
	}
	if req.SeoDescription != "" {
		existing.SeoDescription = req.SeoDescription
	}
	if req.ThumbnailUrl != "" {
		existing.ThumbnailUrl = req.ThumbnailUrl
	}
	if len(req.Tags) > 0 {
		existing.Tags = req.Tags
	}

	if err := h.artService.UpdateArticle(existing); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to update article: "+err.Error())
		return
	}

	respondJSON(w, http.StatusOK, existing)
}

func (h *APIHandler) UploadFile(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20) // 10 MB limit
	if err != nil {
		respondError(w, http.StatusBadRequest, "File size too large (max 10MB)")
		return
	}

	file, header, err := r.FormFile("photo")
	if err != nil {
		file, header, err = r.FormFile("file")
	}
	if err != nil {
		respondError(w, http.StatusBadRequest, "No file uploaded")
		return
	}
	defer file.Close()

	os.MkdirAll("./static/uploads", 0755)

	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = ".png"
	}
	filename := fmt.Sprintf("upload_%d%s", time.Now().UnixNano(), ext)
	dstPath := filepath.Join("./static/uploads", filename)

	dst, err := os.Create(dstPath)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to create destination file")
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to save file")
		return
	}

	url := "/uploads/" + filename
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"url":  url,
		"file": map[string]string{"url": url},
	})
}

func (h *APIHandler) GetArticles(w http.ResponseWriter, r *http.Request) {
	articles, isCached, err := h.artService.GetPublishedArticles(20, 0)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if isCached {
		w.Header().Set("X-Cache", "HIT")
	} else {
		w.Header().Set("X-Cache", "MISS")
	}

	respondJSON(w, http.StatusOK, articles)
}

func (h *APIHandler) GetArticleByID(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 4 {
		respondError(w, http.StatusBadRequest, "Invalid article ID")
		return
	}
	id, err := strconv.Atoi(parts[len(parts)-1])
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid article ID")
		return
	}

	art, err := h.artService.GetArticleByID(id)
	if err != nil || art == nil {
		respondError(w, http.StatusNotFound, "Article not found")
		return
	}

	respondJSON(w, http.StatusOK, art)
}

func (h *APIHandler) SubmitArticle(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	idStr := getPathParam(r.URL.Path, "/api/v1/articles/", "/submit")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid article ID")
		return
	}

	updatedArt, err := h.artService.SubmitDraft(id, user)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, updatedArt)
}

func (h *APIHandler) ApproveThana(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	idStr := getPathParam(r.URL.Path, "/api/v1/articles/", "/approve-thana")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid article ID")
		return
	}

	var req models.ApprovalRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.Note == "" {
		req.Note = "Approved by Thana Manager"
	}

	updatedArt, err := h.artService.ApproveThana(id, user, req.Note)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, updatedArt)
}

func (h *APIHandler) ApproveDistrict(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	idStr := getPathParam(r.URL.Path, "/api/v1/articles/", "/approve-district")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid article ID")
		return
	}

	var req models.ApprovalRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.Note == "" {
		req.Note = "Approved by District Manager"
	}

	updatedArt, err := h.artService.ApproveDistrict(id, user, req.Note)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, updatedArt)
}

func (h *APIHandler) RejectArticle(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	idStr := getPathParam(r.URL.Path, "/api/v1/articles/", "/reject")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid article ID")
		return
	}

	var req models.ApprovalRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.Note == "" {
		req.Note = "Rejected by Manager"
	}

	updatedArt, err := h.artService.RejectArticle(id, user, req.Note)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, updatedArt)
}

func (h *APIHandler) GetPendingQueue(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	queue, err := h.artService.GetPendingQueue(user)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, queue)
}

func (h *APIHandler) GetLeaderboard(w http.ResponseWriter, r *http.Request) {
	entries, isCached, err := h.leadService.GetTopLeaderboard(10)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if isCached {
		w.Header().Set("X-Cache", "HIT")
	} else {
		w.Header().Set("X-Cache", "MISS")
	}

	respondJSON(w, http.StatusOK, entries)
}

func (h *APIHandler) GetAuditLogs(w http.ResponseWriter, r *http.Request) {
	idStr := getPathParam(r.URL.Path, "/api/v1/articles/", "/audit-logs")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid article ID")
		return
	}

	logs, err := h.artService.GetAuditLogs(id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, logs)
}

// User Management Handlers
func (h *APIHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok || user.Role != models.RoleAdmin {
		respondError(w, http.StatusForbidden, "Forbidden: Admin access required")
		return
	}

	users, err := h.userRepo.GetAll()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, users)
}

func (h *APIHandler) UpdateUserRole(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok || user.Role != models.RoleAdmin {
		respondError(w, http.StatusForbidden, "Forbidden: Admin access required")
		return
	}

	var req struct {
		UserID int             `json:"user_id"`
		Role   models.UserRole `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID == 0 || req.Role == "" {
		respondError(w, http.StatusBadRequest, "user_id and role are required")
		return
	}

	if err := h.userRepo.UpdateRole(req.UserID, req.Role); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "User role updated successfully"})
}

func (h *APIHandler) GetUserArticles(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	arts, err := h.artService.GetArticlesByAuthor(user.ID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, arts)
}

func (h *APIHandler) GetUserProfile(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	freshUser, err := h.userRepo.GetByID(user.ID)
	if err != nil || freshUser == nil {
		respondError(w, http.StatusNotFound, "User profile not found")
		return
	}

	articles, _ := h.artService.GetArticlesByAuthor(user.ID)
	publishedCount := 0
	pendingCount := 0
	for _, a := range articles {
		if a.Status == models.StatusPublished {
			publishedCount++
		} else if a.Status == models.StatusPendingThana || a.Status == models.StatusPendingDistrict || a.Status == models.StatusSubmitted || a.Status == models.StatusInProgress {
			pendingCount++
		}
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"user":             freshUser,
		"total_articles":   len(articles),
		"published_count":  publishedCount,
		"pending_count":    pendingCount,
		"badge":            getBadgeTitle(freshUser.TotalPoints, freshUser.Role),
	})
}

func (h *APIHandler) GetUserLedger(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	ledgers, err := h.userRepo.GetUserLedger(user.ID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, ledgers)
}

func (h *APIHandler) CreateLocation(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok || user.Role != models.RoleAdmin {
		respondError(w, http.StatusForbidden, "Forbidden: Admin access required")
		return
	}

	var req models.Location
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" || req.Type == "" {
		respondError(w, http.StatusBadRequest, "Name and type are required")
		return
	}

	if err := h.locRepo.Create(&req); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to create location: "+err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, req)
}

func (h *APIHandler) FlushCache(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok || user.Role != models.RoleAdmin {
		respondError(w, http.StatusForbidden, "Forbidden: Admin access required")
		return
	}

	if err := h.artService.FlushRedisCache(); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to flush cache")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "Redis cache flushed successfully"})
}

func (h *APIHandler) GetAdminArticles(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok || user.Role != models.RoleAdmin {
		respondError(w, http.StatusForbidden, "Forbidden: Admin access required")
		return
	}

	articles, err := h.artService.GetAllArticlesForAdmin()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, articles)
}

func (h *APIHandler) DeleteArticle(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok || user.Role != models.RoleAdmin {
		respondError(w, http.StatusForbidden, "Forbidden: Admin access required")
		return
	}

	idStr := getPathParam(r.URL.Path, "/api/v1/articles/", "")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid article ID")
		return
	}

	if err := h.artService.DeleteArticle(id); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "Article deleted successfully"})
}

func (h *APIHandler) UpdateUserLocation(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok || user.Role != models.RoleAdmin {
		respondError(w, http.StatusForbidden, "Forbidden: Admin access required")
		return
	}

	var req struct {
		UserID     int  `json:"user_id"`
		LocationID *int `json:"location_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID == 0 {
		respondError(w, http.StatusBadRequest, "user_id is required")
		return
	}

	if err := h.userRepo.UpdateLocation(req.UserID, req.LocationID); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "User location assigned successfully"})
}

func (h *APIHandler) AdminOverridePublish(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok || user.Role != models.RoleAdmin {
		respondError(w, http.StatusForbidden, "Forbidden: Admin access required")
		return
	}

	idStr := getPathParam(r.URL.Path, "/api/v1/articles/", "/admin-publish")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid article ID")
		return
	}

	art, err := h.artService.AdminOverridePublish(id, user)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, art)
}

// Category Handlers
func (h *APIHandler) GetCategories(w http.ResponseWriter, r *http.Request) {
	cats, err := h.catRepo.GetAll()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, cats)
}

func (h *APIHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok || user.Role != models.RoleAdmin {
		respondError(w, http.StatusForbidden, "Forbidden: Admin access required")
		return
	}

	var req models.Category
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" || req.Slug == "" {
		respondError(w, http.StatusBadRequest, "Name and slug are required")
		return
	}
	if req.Icon == "" {
		req.Icon = "📰"
	}

	if err := h.catRepo.Create(&req); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, req)
}

func (h *APIHandler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok || user.Role != models.RoleAdmin {
		respondError(w, http.StatusForbidden, "Forbidden: Admin access required")
		return
	}

	idStr := getPathParam(r.URL.Path, "/api/v1/categories/", "")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid category ID")
		return
	}

	if err := h.catRepo.Delete(id); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "Category deleted successfully"})
}

// Admin User Management Handlers
func (h *APIHandler) AdminCreateUser(w http.ResponseWriter, r *http.Request) {
	adminUser, ok := middleware.GetUserFromContext(r.Context())
	if !ok || adminUser.Role != models.RoleAdmin {
		respondError(w, http.StatusForbidden, "Forbidden: Admin access required")
		return
	}

	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Email == "" || req.Password == "" || req.Name == "" {
		respondError(w, http.StatusBadRequest, "Name, email, and password are required")
		return
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	u := &models.User{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: string(hash),
		Role:         req.Role,
		LocationID:   req.LocationID,
		TotalPoints:  100,
	}
	if u.Role == "" {
		u.Role = models.RoleJournalist
	}

	if err := h.userRepo.Create(u); err != nil {
		respondError(w, http.StatusInternalServerError, "User creation failed: "+err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, u)
}

func (h *APIHandler) UpdateUserStatus(w http.ResponseWriter, r *http.Request) {
	adminUser, ok := middleware.GetUserFromContext(r.Context())
	if !ok || adminUser.Role != models.RoleAdmin {
		respondError(w, http.StatusForbidden, "Forbidden: Admin access required")
		return
	}

	var req struct {
		UserID int    `json:"user_id"`
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID == 0 || req.Status == "" {
		respondError(w, http.StatusBadRequest, "user_id and status are required")
		return
	}

	if err := h.userRepo.UpdateStatus(req.UserID, req.Status); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "User status updated successfully"})
}

func (h *APIHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	adminUser, ok := middleware.GetUserFromContext(r.Context())
	if !ok || adminUser.Role != models.RoleAdmin {
		respondError(w, http.StatusForbidden, "Forbidden: Admin access required")
		return
	}

	idStr := getPathParam(r.URL.Path, "/api/v1/users/", "")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	if err := h.userRepo.Delete(id); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "User deleted successfully"})
}

// Multipart Photo Upload Handler
func (h *APIHandler) UploadImage(w http.ResponseWriter, r *http.Request) {
	_, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Max 10MB file upload
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		respondError(w, http.StatusBadRequest, "File size exceeds 10MB limit")
		return
	}

	file, header, err := r.FormFile("photo")
	if err != nil {
		respondError(w, http.StatusBadRequest, "Form file field 'photo' is required")
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".webp" && ext != ".gif" {
		respondError(w, http.StatusBadRequest, "Invalid file format. Allowed: JPG, PNG, WEBP, GIF")
		return
	}

	// Ensure uploads directory exists
	uploadDir := "./static/uploads"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to create upload directory")
		return
	}

	filename := fmt.Sprintf("img_%d_%s%s", time.Now().UnixNano(), strings.TrimSuffix(header.Filename, ext), ext)
	dstPath := filepath.Join(uploadDir, filename)

	dst, err := os.Create(dstPath)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to save file: "+err.Error())
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to write file")
		return
	}

	fileURL := "/uploads/" + filename
	respondJSON(w, http.StatusOK, models.EditorMediaResponse{
		Success: 1,
		File: models.EditorMediaFile{
			Url: fileURL,
		},
	})
}

// Digital Asset Manager Media Handler
func (h *APIHandler) GetMediaAssets(w http.ResponseWriter, r *http.Request) {
	files, err := os.ReadDir("./static/uploads")
	if err != nil {
		respondJSON(w, http.StatusOK, []interface{}{})
		return
	}

	type MediaItem struct {
		Name string `json:"name"`
		Type string `json:"type"`
		Size string `json:"size"`
		Date string `json:"date"`
		URL  string `json:"url"`
	}

	var items []MediaItem
	for _, f := range files {
		if f.IsDir() {
			continue
		}
		info, err := f.Info()
		if err != nil {
			continue
		}
		ext := strings.ToLower(filepath.Ext(f.Name()))
		mediaType := "document"
		if ext == ".png" || ext == ".jpg" || ext == ".jpeg" || ext == ".gif" || ext == ".webp" || ext == ".svg" {
			mediaType = "image"
		}
		sizeKB := fmt.Sprintf("%.1f KB", float64(info.Size())/1024.0)
		if info.Size() > 1024*1024 {
			sizeKB = fmt.Sprintf("%.1f MB", float64(info.Size())/(1024.0*1024.0))
		}
		items = append(items, MediaItem{
			Name: f.Name(),
			Type: mediaType,
			Size: sizeKB,
			Date: info.ModTime().Format("2006-01-02"),
			URL:  "/uploads/" + f.Name(),
		})
	}
	respondJSON(w, http.StatusOK, items)
}

// Journalist Application Handlers
func (h *APIHandler) SubmitJournalistApplication(w http.ResponseWriter, r *http.Request) {
	var req models.CreateApplicationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.FullName == "" || req.Email == "" || req.Phone == "" || req.SampleTitle == "" {
		respondError(w, http.StatusBadRequest, "Full name, email, phone, and sample article title are required")
		return
	}

	app := &models.JournalistApplication{
		FullName:      req.FullName,
		Email:         req.Email,
		Phone:         req.Phone,
		LocationID:    req.LocationID,
		SampleTitle:   req.SampleTitle,
		ExperienceBio: req.ExperienceBio,
	}

	if err := h.appRepo.Create(app); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to submit application: "+err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, map[string]interface{}{
		"message":     "Application submitted successfully! Our editorial desk will review your submission.",
		"application": app,
	})
}

func (h *APIHandler) GetJournalistApplications(w http.ResponseWriter, r *http.Request) {
	_, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	apps, err := h.appRepo.GetAll()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, apps)
}

func (h *APIHandler) ApproveThanaApplication(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok || (user.Role != models.RoleThanaManager && user.Role != models.RoleAdmin) {
		respondError(w, http.StatusForbidden, "Forbidden: Thana Manager access required")
		return
	}

	idStr := getPathParam(r.URL.Path, "/api/v1/journalist-applications/", "/approve-thana")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid application ID")
		return
	}

	if err := h.appRepo.ApproveStage(id, "pending_district", user.Name, "thana_approved_by"); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "Thana Manager approved application. Forwarded to District Manager."})
}

func (h *APIHandler) ApproveDistrictApplication(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok || (user.Role != models.RoleDistrictManager && user.Role != models.RoleAdmin) {
		respondError(w, http.StatusForbidden, "Forbidden: District Manager access required")
		return
	}

	idStr := getPathParam(r.URL.Path, "/api/v1/journalist-applications/", "/approve-district")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid application ID")
		return
	}

	if err := h.appRepo.ApproveStage(id, "pending_division", user.Name, "district_approved_by"); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "District Manager approved application. Forwarded to Division Manager."})
}

func (h *APIHandler) ApproveDivisionApplication(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok || user.Role != models.RoleAdmin { // Division Manager / Admin
		respondError(w, http.StatusForbidden, "Forbidden: Division Manager access required")
		return
	}

	idStr := getPathParam(r.URL.Path, "/api/v1/journalist-applications/", "/approve-division")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid application ID")
		return
	}

	if err := h.appRepo.ApproveStage(id, "pending_admin", user.Name, "division_approved_by"); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "Division Manager approved application. Awaiting Supreme Admin Final Signoff."})
}

func (h *APIHandler) ApproveAdminApplication(w http.ResponseWriter, r *http.Request) {
	adminUser, ok := middleware.GetUserFromContext(r.Context())
	if !ok || adminUser.Role != models.RoleAdmin {
		respondError(w, http.StatusForbidden, "Forbidden: Admin access required")
		return
	}

	idStr := getPathParam(r.URL.Path, "/api/v1/journalist-applications/", "/approve-admin")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid application ID")
		return
	}

	app, err := h.appRepo.GetByID(id)
	if err != nil || app == nil {
		respondError(w, http.StatusNotFound, "Application not found")
		return
	}

	if app.Status == "approved" || app.Status == "rejected" {
		respondError(w, http.StatusBadRequest, "Application has already been processed")
		return
	}

	// Auto-provision Journalist User Account
	defaultPassword := "journalist123"
	hash, _ := bcrypt.GenerateFromPassword([]byte(defaultPassword), bcrypt.DefaultCost)
	u := &models.User{
		Name:         app.FullName,
		Email:        app.Email,
		PasswordHash: string(hash),
		Role:         models.RoleJournalist,
		LocationID:   app.LocationID,
		TotalPoints:  100, // Starting journalist bonus
	}

	if err := h.userRepo.Create(u); err != nil {
		existingUser, errGet := h.userRepo.GetByEmail(app.Email)
		if errGet == nil && existingUser != nil {
			_ = h.userRepo.UpdateRole(existingUser.ID, models.RoleJournalist)
		}
	}

	if err := h.appRepo.ApproveStage(id, "approved", adminUser.Name, "admin_approved_by"); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"message":          "Application approved by Supreme Admin! Journalist account created.",
		"default_password": defaultPassword,
		"user_email":       app.Email,
	})
}

func (h *APIHandler) RejectJournalistApplicationWithReason(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	idStr := getPathParam(r.URL.Path, "/api/v1/journalist-applications/", "/reject")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid application ID")
		return
	}

	var req struct {
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Reason == "" {
		respondError(w, http.StatusBadRequest, "A mandatory rejection reason is required")
		return
	}

	if err := h.appRepo.RejectWithReason(id, req.Reason, user.Name); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{
		"message": "Application rejected with reason recorded.",
		"reason":  req.Reason,
	})
}







func getBadgeTitle(points int, role models.UserRole) string {
	if role == models.RoleAdmin {
		return "👑 Platform Master Admin"
	}
	if role == models.RoleDistrictManager {
		return "🛡️ District Chief Editor"
	}
	if role == models.RoleThanaManager {
		return "⚖️ Thana Editorial Lead"
	}
	if points >= 1000 {
		return "🌟 Star Public Journalist"
	}
	if points >= 500 {
		return "📰 Senior Reporter"
	}
	return "🖋️ Public Journalist"
}

// Helper URL parser
func getPathParam(path, prefix, suffix string) string {
	s := strings.TrimPrefix(path, prefix)
	if suffix != "" {
		s = strings.TrimSuffix(s, suffix)
	}
	return s
}


