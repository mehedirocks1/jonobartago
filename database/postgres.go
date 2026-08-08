package database

import (
	"database/sql"
	"fmt"
	"log"

	"jonobarta/config"

	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

func InitPostgres(cfg *config.Config) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.PostgresDSN())
	if err != nil {
		return nil, fmt.Errorf("failed to open postgres: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping postgres: %w", err)
	}

	log.Println("[PostgreSQL] Connected successfully to database:", cfg.DBName)

	if err := runMigrations(db); err != nil {
		return nil, fmt.Errorf("migration failed: %w", err)
	}

	if err := seedInitialData(db); err != nil {
		return nil, fmt.Errorf("seeding failed: %w", err)
	}

	return db, nil
}

func runMigrations(db *sql.DB) error {
	schema := `
	DO $$ BEGIN
		CREATE TYPE location_type AS ENUM ('division', 'district', 'thana');
	EXCEPTION
		WHEN duplicate_object THEN null;
	END $$;

	DO $$ BEGIN
		CREATE TYPE user_role AS ENUM ('reader', 'journalist', 'thana_manager', 'district_manager', 'admin');
	EXCEPTION
		WHEN duplicate_object THEN null;
	END $$;

	DO $$ BEGIN
		CREATE TYPE article_status AS ENUM ('draft', 'pending_thana', 'pending_district', 'published', 'rejected');
	EXCEPTION
		WHEN duplicate_object THEN null;
	END $$;

	CREATE TABLE IF NOT EXISTS categories (
		id SERIAL PRIMARY KEY,
		name VARCHAR(100) UNIQUE NOT NULL,
		slug VARCHAR(100) UNIQUE NOT NULL,
		icon VARCHAR(50) DEFAULT '📰',
		description TEXT DEFAULT '',
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS locations (
		id SERIAL PRIMARY KEY,
		name VARCHAR(100) NOT NULL,
		type location_type NOT NULL,
		parent_id INT REFERENCES locations(id) ON DELETE SET NULL,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_locations_parent_id ON locations(parent_id);

	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		name VARCHAR(120) NOT NULL,
		email VARCHAR(150) UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		role user_role NOT NULL DEFAULT 'journalist',
		location_id INT REFERENCES locations(id) ON DELETE SET NULL,
		total_points INT NOT NULL DEFAULT 0,
		status VARCHAR(20) NOT NULL DEFAULT 'active',
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);

	ALTER TABLE users ADD COLUMN IF NOT EXISTS status VARCHAR(20) NOT NULL DEFAULT 'active';

	CREATE INDEX IF NOT EXISTS idx_users_location_role ON users(location_id, role);
	CREATE INDEX IF NOT EXISTS idx_users_total_points ON users(total_points DESC);

	CREATE TABLE IF NOT EXISTS articles (
		id SERIAL PRIMARY KEY,
		title VARCHAR(255) NOT NULL,
		content TEXT NOT NULL,
		status article_status NOT NULL DEFAULT 'draft',
		author_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		location_id INT NOT NULL REFERENCES locations(id) ON DELETE RESTRICT,
		category_id INT REFERENCES categories(id) ON DELETE SET NULL,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);

	ALTER TABLE articles ADD COLUMN IF NOT EXISTS category_id INT REFERENCES categories(id) ON DELETE SET NULL;

	CREATE INDEX IF NOT EXISTS idx_articles_status_location ON articles(status, location_id);
	CREATE INDEX IF NOT EXISTS idx_articles_author_id ON articles(author_id);

	CREATE TABLE IF NOT EXISTS approval_logs (
		id SERIAL PRIMARY KEY,
		article_id INT NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
		manager_id INT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
		from_status article_status NOT NULL,
		to_status article_status NOT NULL,
		action_note TEXT DEFAULT '',
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_approval_logs_article_id ON approval_logs(article_id);

	CREATE TABLE IF NOT EXISTS gamification_ledgers (
		id SERIAL PRIMARY KEY,
		user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		article_id INT REFERENCES articles(id) ON DELETE SET NULL,
		points INT NOT NULL,
		reason VARCHAR(255) NOT NULL,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_gamification_user_id ON gamification_ledgers(user_id);

	CREATE TABLE IF NOT EXISTS journalist_applications (
		id SERIAL PRIMARY KEY,
		full_name VARCHAR(150) NOT NULL,
		email VARCHAR(150) NOT NULL,
		phone VARCHAR(50) NOT NULL,
		location_id INT REFERENCES locations(id) ON DELETE SET NULL,
		sample_title VARCHAR(255) NOT NULL,
		experience_bio TEXT NOT NULL,
		status VARCHAR(30) NOT NULL DEFAULT 'pending_thana',
		rejection_reason TEXT DEFAULT '',
		rejected_by_name VARCHAR(120) DEFAULT '',
		thana_approved_by VARCHAR(120) DEFAULT '',
		district_approved_by VARCHAR(120) DEFAULT '',
		division_approved_by VARCHAR(120) DEFAULT '',
		admin_approved_by VARCHAR(120) DEFAULT '',
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);

	ALTER TABLE journalist_applications ADD COLUMN IF NOT EXISTS rejection_reason TEXT DEFAULT '';
	ALTER TABLE journalist_applications ADD COLUMN IF NOT EXISTS rejected_by_name VARCHAR(120) DEFAULT '';
	ALTER TABLE journalist_applications ADD COLUMN IF NOT EXISTS thana_approved_by VARCHAR(120) DEFAULT '';
	ALTER TABLE journalist_applications ADD COLUMN IF NOT EXISTS district_approved_by VARCHAR(120) DEFAULT '';
	ALTER TABLE journalist_applications ADD COLUMN IF NOT EXISTS division_approved_by VARCHAR(120) DEFAULT '';
	ALTER TABLE journalist_applications ADD COLUMN IF NOT EXISTS admin_approved_by VARCHAR(120) DEFAULT '';

	CREATE INDEX IF NOT EXISTS idx_applications_status ON journalist_applications(status);
	`

	_, err := db.Exec(schema)
	if err != nil {
		return err
	}

	log.Println("[PostgreSQL] Migrations executed successfully.")
	return nil
}

func seedInitialData(db *sql.DB) error {
	// Seed Categories
	var catCount int
	_ = db.QueryRow("SELECT COUNT(*) FROM categories").Scan(&catCount)
	if catCount == 0 {
		log.Println("[PostgreSQL] Seeding default news categories...")
		defaultCats := []struct {
			name, slug, icon, desc string
		}{
			{"National", "national", "🔴", "National Bangladesh news and developments."},
			{"Politics", "politics", "🏛️", "Government policies, parliamentary updates, and governance."},
			{"Economy", "economy", "📈", "Trade, business, banking, and market trends."},
			{"Technology", "technology", "💻", "Digital Bangladesh, IT infrastructure, and innovation."},
			{"Sports", "sports", "⚽", "Cricket, football, and international athletics."},
			{"Culture", "culture", "🎨", "Art, heritage, literature, and lifestyle."},
		}
		for _, c := range defaultCats {
			_, _ = db.Exec("INSERT INTO categories (name, slug, icon, description) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING",
				c.name, c.slug, c.icon, c.desc)
		}
	}
	var locCount int
	err := db.QueryRow("SELECT COUNT(*) FROM locations").Scan(&locCount)
	if err != nil {
		return err
	}

	if locCount == 0 {
		log.Println("[PostgreSQL] Seeding initial location hierarchy...")
		var dhakaDivID, dhakaDistID int

		err = db.QueryRow("INSERT INTO locations (name, type, parent_id) VALUES ($1, $2, NULL) RETURNING id", "Dhaka Division", "division").Scan(&dhakaDivID)
		if err != nil {
			return err
		}

		err = db.QueryRow("INSERT INTO locations (name, type, parent_id) VALUES ($1, $2, $3) RETURNING id", "Dhaka District", "district", dhakaDivID).Scan(&dhakaDistID)
		if err != nil {
			return err
		}

		thanas := []string{"Dhanmondi", "Mirpur", "Gulshan", "Savar"}
		for _, t := range thanas {
			_, err = db.Exec("INSERT INTO locations (name, type, parent_id) VALUES ($1, $2, $3)", t, "thana", dhakaDistID)
			if err != nil {
				return err
			}
		}
		log.Println("[PostgreSQL] Location seed completed.")
	}

	var userCount int
	err = db.QueryRow("SELECT COUNT(*) FROM users").Scan(&userCount)
	if err != nil {
		return err
	}

	if userCount == 0 {
		log.Println("[PostgreSQL] Seeding default users (Admin, Managers, Journalist)...")
		hashPassword := func(p string) string {
			h, _ := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
			return string(h)
		}

		// Admin
		_, err = db.Exec("INSERT INTO users (name, email, password_hash, role, total_points) VALUES ($1, $2, $3, $4, $5)",
			"Super Admin", "admin@jonobarta.com", hashPassword("admin123"), "admin", 100)

		// Thana Manager (Dhanmondi, ID 3)
		var dhanmondiID int
		_ = db.QueryRow("SELECT id FROM locations WHERE name = 'Dhanmondi' AND type = 'thana'").Scan(&dhanmondiID)

		_, err = db.Exec("INSERT INTO users (name, email, password_hash, role, location_id, total_points) VALUES ($1, $2, $3, $4, $5, $6)",
			"Dhanmondi Manager", "thana.manager@jonobarta.com", hashPassword("manager123"), "thana_manager", dhanmondiID, 50)

		// District Manager (Dhaka District, ID 2)
		var dhakaDistID int
		_ = db.QueryRow("SELECT id FROM locations WHERE name = 'Dhaka District' AND type = 'district'").Scan(&dhakaDistID)

		_, err = db.Exec("INSERT INTO users (name, email, password_hash, role, location_id, total_points) VALUES ($1, $2, $3, $4, $5, $6)",
			"Dhaka District Manager", "district.manager@jonobarta.com", hashPassword("manager123"), "district_manager", dhakaDistID, 75)

		// Journalist (Dhanmondi)
		_, err = db.Exec("INSERT INTO users (name, email, password_hash, role, location_id, total_points) VALUES ($1, $2, $3, $4, $5, $6)",
			"Md. Hasan", "journalist@jonobarta.com", hashPassword("reporter123"), "journalist", dhanmondiID, 710)

		log.Println("[PostgreSQL] Initial user seed completed.")
	}

	// Always ensure admin@example.com exists
	var adminExCount int
	_ = db.QueryRow("SELECT COUNT(*) FROM users WHERE email = 'admin@example.com'").Scan(&adminExCount)
	if adminExCount == 0 {
		hash, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		_, err = db.Exec("INSERT INTO users (name, email, password_hash, role, total_points) VALUES ($1, $2, $3, $4, $5)",
			"System Administrator", "admin@example.com", string(hash), "admin", 500)
		if err == nil {
			log.Println("[PostgreSQL] User admin@example.com created successfully.")
		}
	}

	// Seed Published Articles for all Categories if article count is low
	var artCount int
	_ = db.QueryRow("SELECT COUNT(*) FROM articles").Scan(&artCount)
	if artCount < 5 {
		log.Println("[PostgreSQL] Seeding published news articles across all categories...")
		var adminID int
		_ = db.QueryRow("SELECT id FROM users WHERE role = 'admin' LIMIT 1").Scan(&adminID)
		var dhanmondiID int
		_ = db.QueryRow("SELECT id FROM locations WHERE name = 'Dhanmondi' LIMIT 1").Scan(&dhanmondiID)
		if dhanmondiID == 0 {
			dhanmondiID = 1
		}

		sampleArticles := []struct {
			title, content string
			catID, locID   int
		}{
			{
				title:   "Dhaka Metro Rail Line Expansion Reaches New Milestone in Urban Mobility",
				content: "The Dhaka Mass Transit Company Limited announced today that the MRT Line-6 extension has completed structural testing, shortening travel times across the capital. Engineers confirmed that safety audits were signed off yesterday.",
				catID:   1, // National
				locID:   dhanmondiID,
			},
			{
				title:   "Parliament Approves Digital Infrastructure Governance Reform Act",
				content: "Lawmakers in Dhaka unanimously passed the updated Digital Governance Bill, establishing modern oversight frameworks for data protection, broadband expansion, and electronic public services nationwide.",
				catID:   2, // Politics
				locID:   dhanmondiID,
			},
			{
				title:   "Bangladesh Export Revenues Cross New Quarterly Financial Target",
				content: "Official trade figures released by the Export Promotion Bureau show a 14.8% surge in ready-made garment exports, boosted by high European demand and upgraded factory automation.",
				catID:   3, // Economy
				locID:   dhanmondiID,
			},
			{
				title:   "National AI & High-Performance Cloud Data Hub Launched in Saver",
				content: "State Minister for ICT inaugurated a state-of-the-art supercomputing facility designed to empower local software engineers, AI researchers, and university tech incubators across Bangladesh.",
				catID:   4, // Technology
				locID:   dhanmondiID,
			},
			{
				title:   "Tigers Secure Thrilling ODI Series Victory in Final Overs Match",
				content: "The Bangladesh National Cricket Team delivered an unforgettable performance under pressure, bowling out opposition batsmen in the final over to seal the series 2-1 before a roaring home crowd.",
				catID:   5, // Sports
				locID:   dhanmondiID,
			},
			{
				title:   "Ekushey Book Fair Celebrates Bengal Heritage & Contemporary Literature",
				content: "Thousands of book lovers gathered at Bangla Academy premises as publishers unveiled hundreds of new Bengali fiction, poetry, and historical archives during the national cultural festival.",
				catID:   6, // Culture
				locID:   dhanmondiID,
			},
		}

		for _, sa := range sampleArticles {
			_, _ = db.Exec(`
				INSERT INTO articles (title, content, status, author_id, location_id, category_id, created_at, updated_at)
				VALUES ($1, $2, 'published', $3, $4, $5, NOW(), NOW())
			`, sa.title, sa.content, adminID, sa.locID, sa.catID)
		}
	}

	return nil
}
