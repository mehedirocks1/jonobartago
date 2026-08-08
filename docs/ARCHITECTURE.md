# Jonobarta Ecosystem - Architecture & Systems Blueprint

## 1. System Overview

Jonobarta is a high-performance **Headless Hyperlocal Press & Digital Publishing Ecosystem** engineered specifically for Bangladesh's multi-tiered administrative structure (**Division $\rightarrow$ District $\rightarrow$ Thana**).

```
                                  [ PUBLIC READERS ]
                                          |
                                          v
                              +-----------------------+
                              |   https://news.com    |
                              | (Next.js Port 3000)   |
                              +-----------+-----------+
                                          |
                                          | Read-Only REST API (JSON)
                                          v
                              +-----------------------+
                              |   REST API Backend    |
                              | (Go Core Port 8080)   |
                              +-----------+-----------+
                                   |             |
                 Cache-Aside       |             | Relational DB
                 Cache Layer       v             v Storage
                             +----------+   +------------+
                             |  Redis   |   | PostgreSQL |
                             |  (6379)  |   |   (5432)   |
                             +----------+   +------------+
                                                 ^
                                                 | JWT Bearer Token Auth
                                                 |
                                     +-----------------------+
                                     |   Admin Control Desk  |
                                     | (Staff & Admin Only)  |
                                     +-----------------------+
                                         [ STAFF / ADMIN ]
```

---

## 2. Core Architectural Pillars

### 1. Headless Decoupled Public Newspaper Portal (`http://localhost:3000`)
- Built with **Next.js 14 (App Router)** and **Tailwind-free Vanilla CSS design system**.
- **Pure Prothom Alo News Layout**: Features distinct category blocks (*National*, *Politics*, *Economy*, *Technology*, *Sports Gallery*, *Culture & Art*), breaking marquee ticker, and lead hero blocks.
- **Zero Exposed Infrastructure**: Public newspaper header contains zero control panel or internal port links to keep backend systems 100% shielded from readers and potential security scanners.
- **Light & Dark Mode Switcher**: Built-in theme switcher (`☀️ Light / 🌙 Dark`) with smooth CSS custom variables and `localStorage` persistence.
- **Apply to Become a Public Journalist**: Clean modal form allowing readers to submit journalist recruitment applications (`Full Name`, `Email`, `Phone`, `Target Thana`, `Sample Story Title`, `Bio/Experience`).

### 2. Go API Backend Core (`http://localhost:8080`)
- Built with **Go 1.22+ Standard Library (`net/http`)** and `github.com/lib/pq`.
- Handles cryptographic **JWT Authentication**, **Role-Based Access Control (RBAC)**, **Database Migrations**, **Multipart Photo Upload Engine**, and **Redis Cache-Aside Invalidation**.

### 3. Database & Caching Architecture
- **PostgreSQL 18 (`jonobarta`)**: Relational storage for locations, users, categories, articles, approval audit logs, gamification points ledgers, and journalist applications.
- **Redis Cache-Aside Engine (`127.0.0.1:6379`)**: Caches published news feeds and regional leaderboards. Responses include `X-Cache: HIT` or `X-Cache: MISS` headers. Automatically invalidates caches whenever an article is published or admin flushes the cache.

### 4. Quintype MS Word-Style Editorial Rich Text Editor
- Integrated formatting toolbar (**Bold**, *Italic*, <u>Underline</u>, ~~Strikethrough~~, H1/H2/H3, Blockquotes, Bullet/Numbered Lists, Alignments, Links, Web Images, and Device Photo Uploads).

### 5. Multipart Photo Upload Engine
- Endpoint `POST /api/v1/upload` accepts device image files up to 10MB (`.jpg`, `.jpeg`, `.png`, `.webp`, `.gif`), saves to `static/uploads/`, and returns uploaded URL `/uploads/...`.

---

## 3. Security & Isolation Matrix

| Access Layer | Domain / URL | Auth Requirement | Allowed Operations |
|---|---|---|---|
| **Public Reader** | `http://localhost:3000` | Anonymous | Read Published News, Filter Locations/Categories, Submit Journalist Application |
| **Public Journalist** | `http://localhost:8080` | JWT (`Role: journalist`) | Create Drafts, Submit to Thana Pipeline, View Personal Points Ledger |
| **Thana Manager** | `http://localhost:8080` | JWT (`Role: thana_manager`) | Review Thana Pending Queue, Approve/Reject Articles |
| **District Manager**| `http://localhost:8080` | JWT (`Role: district_manager`)| Review District Pending Queue, Approve to Publish, Award Points |
| **Supreme Admin** | `http://localhost:8080` | JWT (`Role: admin`) | Full Managerial Control: User CRUD, Category Taxonomy, Journalist App Approvals, Post Override, Flush Cache |
