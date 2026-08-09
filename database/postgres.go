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
		CREATE TYPE article_status AS ENUM ('draft', 'pending_thana', 'pending_district', 'published', 'rejected', 'in_progress', 'submitted', 'archived');
	EXCEPTION
		WHEN duplicate_object THEN
			BEGIN
				ALTER TYPE article_status ADD VALUE IF NOT EXISTS 'in_progress';
			EXCEPTION WHEN duplicate_object THEN END;
			BEGIN
				ALTER TYPE article_status ADD VALUE IF NOT EXISTS 'submitted';
			EXCEPTION WHEN duplicate_object THEN END;
			BEGIN
				ALTER TYPE article_status ADD VALUE IF NOT EXISTS 'archived';
			EXCEPTION WHEN duplicate_object THEN END;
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
	ALTER TABLE articles ADD COLUMN IF NOT EXISTS headline VARCHAR(255) DEFAULT '';
	ALTER TABLE articles ADD COLUMN IF NOT EXISTS sub_headline VARCHAR(500) DEFAULT '';
	ALTER TABLE articles ADD COLUMN IF NOT EXISTS seo_title VARCHAR(255) DEFAULT '';
	ALTER TABLE articles ADD COLUMN IF NOT EXISTS seo_description TEXT DEFAULT '';
	ALTER TABLE articles ADD COLUMN IF NOT EXISTS slug VARCHAR(255) DEFAULT '';
	ALTER TABLE articles ADD COLUMN IF NOT EXISTS thumbnail_url VARCHAR(500) DEFAULT '';
	ALTER TABLE articles ADD COLUMN IF NOT EXISTS tags JSONB DEFAULT '[]'::jsonb;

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
			{"জাতীয় (National)", "national", "🔴", "বাংলাদেশের জাতীয় খবর ও সর্বশেষ আপডেট।"},
			{"রাজনীতি (Politics)", "politics", "🏛️", "সরকারি নীতি, সংসদীয় সংবাদ ও রাজনৈতিক আপডেট।"},
			{"অর্থনীতি (Economy)", "economy", "📈", "বাণিজ্য, ব্যবসা, ব্যাংকিং ও বাজার পরিস্থিতি।"},
			{"তথ্যপ্রযুক্তি (Tech)", "technology", "💻", "ডিজিটাল বাংলাদেশ, আইটি অবকাঠামো ও উদ্ভাবন।"},
			{"খেলাধুলা (Sports)", "sports", "⚽", "ক্রিকেট, ফুটবল ও আন্তর্জাতিক ক্রীড়া সংবাদ।"},
			{"সারাদেশ (District)", "district", "📍", "দেশের ৬৪ জেলা ও সকল থানার মাঠপর্যায়ের খবর।"},
			{"বিনোদন (Culture)", "entertainment", "🎬", "চলচ্চিত্র, নাটক, সাহিত্য ও বিনোদন জগত।"},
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

	return nil
}
