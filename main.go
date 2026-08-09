package main

import (
	"log"
	"net/http"
	"strings"

	"jonobarta/config"
	"jonobarta/database"
	"jonobarta/handlers"
	"jonobarta/middleware"
	"jonobarta/repository"
	"jonobarta/services"
)

func main() {
	log.Println("[Jonobarta] Initializing Go Headless Core Backend API...")

	cfg := config.LoadConfig()

	// 1. PostgreSQL DB Init
	db, err := database.InitPostgres(cfg)
	if err != nil {
		log.Fatalf("Fatal PostgreSQL error: %v", err)
	}

	// 2. Redis Client Init
	redisClient, err := database.InitRedis(cfg)
	if err != nil {
		log.Fatalf("Fatal Redis error: %v", err)
	}

	// 3. Repositories
	userRepo := repository.NewUserRepository(db)
	locRepo := repository.NewLocationRepository(db)
	artRepo := repository.NewArticleRepository(db)
	catRepo := repository.NewCategoryRepository(db)
	appRepo := repository.NewApplicationRepository(db)

	// 4. Services
	artService := services.NewArticleService(artRepo, userRepo, redisClient)
	leadService := services.NewLeaderboardService(userRepo, redisClient)

	// 5. Handlers
	h := handlers.NewAPIHandler(cfg, userRepo, locRepo, catRepo, appRepo, artService, leadService)

	// 6. Router Setup
	mux := http.NewServeMux()
	authMW := middleware.AuthMiddleware(cfg.JWTSecret)

	// Public Routes
	mux.HandleFunc("/api/v1/health", h.HealthCheck)
	mux.HandleFunc("/api/v1/auth/register", h.Register)
	mux.HandleFunc("/api/v1/auth/login", h.Login)
	mux.HandleFunc("/api/v1/journalist-applications", h.SubmitJournalistApplication)
	mux.HandleFunc("/api/v1/categories", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			h.GetCategories(w, r)
		} else if r.Method == http.MethodPost {
			authMW(http.HandlerFunc(h.CreateCategory)).ServeHTTP(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/api/v1/categories/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			authMW(http.HandlerFunc(h.DeleteCategory)).ServeHTTP(w, r)
		} else {
			http.NotFound(w, r)
		}
	})
	mux.HandleFunc("/api/v1/locations", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			h.GetLocations(w, r)
		} else if r.Method == http.MethodPost {
			authMW(http.HandlerFunc(h.CreateLocation)).ServeHTTP(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/api/v1/leaderboard", h.GetLeaderboard)
	mux.HandleFunc("/api/v1/articles", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			h.GetArticles(w, r)
		} else if r.Method == http.MethodPost {
			authMW(http.HandlerFunc(h.CreateArticle)).ServeHTTP(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Dynamic Article Workflow Sub-routes
	mux.HandleFunc("/api/v1/articles/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if r.Method == http.MethodPut {
			authMW(http.HandlerFunc(h.UpdateArticle)).ServeHTTP(w, r)
			return
		}
		if r.Method == http.MethodDelete {
			authMW(http.HandlerFunc(h.DeleteArticle)).ServeHTTP(w, r)
			return
		}
		switch {
		case strings.HasSuffix(path, "/submit"):
			authMW(http.HandlerFunc(h.SubmitArticle)).ServeHTTP(w, r)
		case strings.HasSuffix(path, "/approve-thana"):
			authMW(http.HandlerFunc(h.ApproveThana)).ServeHTTP(w, r)
		case strings.HasSuffix(path, "/approve-district"):
			authMW(http.HandlerFunc(h.ApproveDistrict)).ServeHTTP(w, r)
		case strings.HasSuffix(path, "/reject"):
			authMW(http.HandlerFunc(h.RejectArticle)).ServeHTTP(w, r)
		case strings.HasSuffix(path, "/admin-publish"):
			authMW(http.HandlerFunc(h.AdminOverridePublish)).ServeHTTP(w, r)
		case strings.HasSuffix(path, "/audit-logs"):
			h.GetAuditLogs(w, r)
		default:
			if r.Method == http.MethodGet {
				h.GetArticleByID(w, r)
			} else {
				http.NotFound(w, r)
			}
		}
	})

	// Protected User & Staff Routes
	mux.Handle("/api/v1/dashboard/pending", authMW(http.HandlerFunc(h.GetPendingQueue)))
	mux.Handle("/api/v1/user/articles", authMW(http.HandlerFunc(h.GetUserArticles)))
	mux.Handle("/api/v1/user/profile", authMW(http.HandlerFunc(h.GetUserProfile)))
	mux.Handle("/api/v1/user/ledger", authMW(http.HandlerFunc(h.GetUserLedger)))

	// Admin Control Routes
	mux.Handle("/api/v1/admin/articles", authMW(http.HandlerFunc(h.GetAdminArticles)))
	mux.HandleFunc("/api/v1/users", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			authMW(http.HandlerFunc(h.GetUsers)).ServeHTTP(w, r)
		} else if r.Method == http.MethodPost {
			authMW(http.HandlerFunc(h.AdminCreateUser)).ServeHTTP(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/api/v1/users/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			authMW(http.HandlerFunc(h.DeleteUser)).ServeHTTP(w, r)
		} else {
			http.NotFound(w, r)
		}
	})
	mux.Handle("/api/v1/users/role", authMW(http.HandlerFunc(h.UpdateUserRole)))
	mux.Handle("/api/v1/users/status", authMW(http.HandlerFunc(h.UpdateUserStatus)))
	mux.Handle("/api/v1/admin/flush-cache", authMW(http.HandlerFunc(h.FlushCache)))

	// Journalist Recruitment Applications Pipeline Routes
	mux.Handle("/api/v1/journalist-applications/queue", authMW(http.HandlerFunc(h.GetJournalistApplications)))
	mux.HandleFunc("/api/v1/journalist-applications/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		switch {
		case strings.HasSuffix(path, "/approve-thana"):
			authMW(http.HandlerFunc(h.ApproveThanaApplication)).ServeHTTP(w, r)
		case strings.HasSuffix(path, "/approve-district"):
			authMW(http.HandlerFunc(h.ApproveDistrictApplication)).ServeHTTP(w, r)
		case strings.HasSuffix(path, "/approve-division"):
			authMW(http.HandlerFunc(h.ApproveDivisionApplication)).ServeHTTP(w, r)
		case strings.HasSuffix(path, "/approve-admin"):
			authMW(http.HandlerFunc(h.ApproveAdminApplication)).ServeHTTP(w, r)
		case strings.HasSuffix(path, "/reject"):
			authMW(http.HandlerFunc(h.RejectJournalistApplicationWithReason)).ServeHTTP(w, r)
		default:
			http.NotFound(w, r)
		}
	})

	// Upload & Media Routes
	mux.Handle("/api/v1/upload", authMW(http.HandlerFunc(h.UploadImage)))
	mux.Handle("/api/v1/media", authMW(http.HandlerFunc(h.GetMediaAssets)))

	// Web Admin Control Panel Dashboard UI & Uploads
	uploadsFs := http.FileServer(http.Dir("./static/uploads"))
	mux.Handle("/uploads/", http.StripPrefix("/uploads/", uploadsFs))

	fs := http.FileServer(http.Dir("./static"))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		// Serve index.html for root /, /admin, or any Admin SPA route without file extensions
		if r.URL.Path == "/" || r.URL.Path == "/admin" || r.URL.Path == "/admin/" || (!strings.Contains(r.URL.Path, ".") && !strings.HasPrefix(r.URL.Path, "/uploads")) {
			http.ServeFile(w, r, "./static/index.html")
			return
		}
		fs.ServeHTTP(w, r)
	})

	// Global CORS Wrapper
	corsMux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Cache")
		w.Header().Set("Access-Control-Expose-Headers", "X-Cache")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		mux.ServeHTTP(w, r)
	})

	log.Printf("[Jonobarta] Server running and listening on http://localhost:%s\n", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, corsMux); err != nil {
		log.Fatalf("Server startup failed: %v", err)
	}
}
