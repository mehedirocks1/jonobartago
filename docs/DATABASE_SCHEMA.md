# Jonobarta PostgreSQL Database Schema Reference

Database Name: `jonobarta`
RDBMS: PostgreSQL 18

---

## Entity Relationship Diagram (ERD Overview)

```
[categories] (1) ------ (<) [articles] (>) ------ (1) [locations]
                              |   |                      ^
                              |   +--- (>) [users] (1)---+
                              |              |
                              +-> (1:N) [approval_audit_logs]
                              +-> (1:N) [gamification_ledgers]

[journalist_applications] (>) ------ (1) [locations]
```

---

## 1. Table Definitions

### `categories`
Stores news taxonomy classification categories.
- `id` SERIAL PRIMARY KEY
- `name` VARCHAR(100) UNIQUE NOT NULL
- `slug` VARCHAR(100) UNIQUE NOT NULL
- `icon` VARCHAR(50) DEFAULT '📰'
- `description` TEXT DEFAULT ''
- `created_at` TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP

### `locations`
Stores administrative location hierarchy (Division, District, Thana).
- `id` SERIAL PRIMARY KEY
- `name` VARCHAR(100) NOT NULL
- `type` ENUM (`division`, `district`, `thana`) NOT NULL
- `parent_id` INT REFERENCES `locations(id)` ON DELETE SET NULL
- `created_at` TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP

### `users`
Stores user accounts, roles, gamification scores, and account status.
- `id` SERIAL PRIMARY KEY
- `name` VARCHAR(120) NOT NULL
- `email` VARCHAR(150) UNIQUE NOT NULL
- `password_hash` TEXT NOT NULL
- `role` ENUM (`reader`, `journalist`, `thana_manager`, `district_manager`, `admin`) DEFAULT 'journalist'
- `location_id` INT REFERENCES `locations(id)` ON DELETE SET NULL
- `total_points` INT NOT NULL DEFAULT 0
- `status` VARCHAR(20) NOT NULL DEFAULT 'active' (`active`, `suspended`, `banned`)
- `created_at` TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP

### `articles`
Stores news content, status state machine, category, and location linkage.
- `id` SERIAL PRIMARY KEY
- `title` VARCHAR(255) NOT NULL
- `content` TEXT NOT NULL
- `status` ENUM (`draft`, `pending_thana`, `pending_district`, `published`, `rejected`) DEFAULT 'draft'
- `author_id` INT REFERENCES `users(id)` ON DELETE CASCADE
- `location_id` INT REFERENCES `locations(id)` ON DELETE RESTRICT
- `category_id` INT REFERENCES `categories(id)` ON DELETE SET NULL
- `created_at` TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
- `updated_at` TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP

### `approval_audit_logs`
Stores immutable editorial state machine transition audit trails.
- `id` SERIAL PRIMARY KEY
- `article_id` INT REFERENCES `articles(id)` ON DELETE CASCADE
- `manager_id` INT REFERENCES `users(id)` ON DELETE SET NULL
- `from_status` article_status NOT NULL
- `to_status` article_status NOT NULL
- `action_note` TEXT NOT NULL
- `created_at` TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP

### `gamification_ledgers`
Stores transaction ledger records for user score point changes.
- `id` SERIAL PRIMARY KEY
- `user_id` INT REFERENCES `users(id)` ON DELETE CASCADE
- `article_id` INT REFERENCES `articles(id)` ON DELETE SET NULL
- `points` INT NOT NULL
- `reason` TEXT NOT NULL
- `created_at` TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP

### `journalist_applications`
Stores public recruitment applications submitted by aspiring journalists.
- `id` SERIAL PRIMARY KEY
- `full_name` VARCHAR(150) NOT NULL
- `email` VARCHAR(150) NOT NULL
- `phone` VARCHAR(50) NOT NULL
- `location_id` INT REFERENCES `locations(id)` ON DELETE SET NULL
- `sample_title` VARCHAR(255) NOT NULL
- `experience_bio` TEXT NOT NULL
- `status` VARCHAR(20) NOT NULL DEFAULT 'pending' (`pending`, `approved`, `rejected`)
- `created_at` TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
