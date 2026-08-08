# Jonobarta Platform Setup & Run Guide

---

## 1. Prerequisites

1. **Go 1.22+**: `C:\Program Files\Go\bin\go.exe`
2. **PostgreSQL 18**: Running on `127.0.0.1:5432`, database `jonobarta` (`postgres` / `admin123`).
3. **Redis**: Running on `127.0.0.1:6379`.
4. **Node.js v22+**: `C:\laragon\bin\nodejs\node-v22\npm.cmd`

---

## 2. Step-by-Step Server Launch

### Step 1: Start Redis Server
```powershell
& "C:\laragon\bin\redis\redis-x64-5.0.14.1\redis-server.exe" "C:\laragon\bin\redis\redis-x64-5.0.14.1\redis.windows.conf"
```

### Step 2: Start Go Core API Backend (Port 8080)
```powershell
cd c:\jonobarta
& "C:\Program Files\Go\bin\go.exe" run main.go
```
*Output will confirm PostgreSQL connection, database migration execution, category seeding, Redis connection, and server listening on `http://localhost:8080`.*

### Step 3: Start Next.js Public Newspaper Portal (Port 3000)
```powershell
cd c:\jonobarta\frontend
$env:PATH = "C:\laragon\bin\nodejs\node-v22;" + $env:PATH
npm run dev
```

---

## 3. Verifying System Endpoints

### 1. Public Prothom Alo News Website
Open [http://localhost:3000](http://localhost:3000) in your browser.

### 2. Supreme Admin Control Desk
Open [http://localhost:8080](http://localhost:8080) in your browser.
Log in with: `admin@example.com` / `admin123`.

### 3. Run Automated Integration Test Suite
```powershell
cd c:\jonobarta
& "C:\Program Files\Go\bin\go.exe" run scripts/test_workflow.go
```
