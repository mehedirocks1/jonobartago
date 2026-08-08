# Jonobarta REST API Documentation

Base URL: `http://localhost:8080/api/v1`

---

## 1. Authentication Endpoints

### `POST /api/v1/auth/register`
Creates a public reader account.
- **Request Body**:
  ```json
  {
    "name": "Public Reader",
    "email": "reader@example.com",
    "password": "password123",
    "role": "reader"
  }
  ```
- **Response (`201 Created`)**: User object.

### `POST /api/v1/auth/login`
Authenticates a user and issues a JWT token.
- **Request Body**:
  ```json
  {
    "email": "admin@example.com",
    "password": "admin123"
  }
  ```
- **Response (`200 OK`)**:
  ```json
  {
    "token": "eyJhbGciOiJIUzI1Ni...",
    "user": {
      "id": 5,
      "name": "System Administrator",
      "email": "admin@example.com",
      "role": "admin",
      "total_points": 500
    }
  }
  ```

---

## 2. Categories & Taxonomy

### `GET /api/v1/categories`
Returns all news categories.
- **Response (`200 OK`)**: Array of category objects (`id`, `name`, `slug`, `icon`, `description`).

### `POST /api/v1/categories` *(Admin Only)*
Creates a new news category.
- **Header**: `Authorization: Bearer <token>`
- **Request Body**:
  ```json
  {
    "name": "Science & Innovation",
    "slug": "science",
    "icon": "🔬",
    "description": "Scientific discoveries and research."
  }
  ```

### `DELETE /api/v1/categories/{id}` *(Admin Only)*
Deletes a category by ID.

---

## 3. Locations API

### `GET /api/v1/locations`
Returns administrative location hierarchy (Divisions, Districts, Thanas).

### `POST /api/v1/locations` *(Admin Only)*
Creates a new administrative location.

---

## 4. Articles & Editorial Workflow API

### `GET /api/v1/articles`
Returns published news articles.
- **Response Headers**: `X-Cache: HIT` or `X-Cache: MISS`
- **Response (`200 OK`)**: Array of published article objects with `category_name` and `location_name`.

### `POST /api/v1/articles` *(Journalist/Admin)*
Creates a new draft article.
- **Header**: `Authorization: Bearer <token>`
- **Request Body**:
  ```json
  {
    "title": "New Infrastructure Development",
    "content": "<p>Formatted HTML content...</p>",
    "location_id": 3,
    "category_id": 1
  }
  ```

### `POST /api/v1/articles/{id}/submit` *(Journalist)*
Submits a draft article to Thana Manager review (`draft` $\rightarrow$ `pending_thana`).

### `POST /api/v1/articles/{id}/approve-thana` *(Thana Manager)*
Thana Manager approves article (`pending_thana` $\rightarrow$ `pending_district`).

### `POST /api/v1/articles/{id}/approve-district` *(District Manager)*
District Manager approves article for publishing (`pending_district` $\rightarrow$ `published`). Awards +50 points to author.

### `POST /api/v1/articles/{id}/reject` *(Staff)*
Rejects an article (`rejected`).

### `POST /api/v1/articles/{id}/admin-publish` *(Admin Only)*
Admin direct override to immediately publish any article.

### `GET /api/v1/articles/{id}/audit-logs`
Returns complete approval audit trail logs for an article.

---

## 5. Photo Upload Engine API

### `POST /api/v1/upload` *(Authenticated)*
Uploads a photo file from device.
- **Header**: `Authorization: Bearer <token>`, `Content-Type: multipart/form-data`
- **Form Field**: `photo` (file, max 10MB)
- **Response (`200 OK`)**:
  ```json
  {
    "url": "/uploads/img_178603899_photo.jpg",
    "filename": "img_178603899_photo.jpg"
  }
  ```

---

## 6. Journalist Recruitment Applications API

### `POST /api/v1/journalist-applications` *(Public)*
Submits a journalist recruitment application.
- **Request Body**:
  ```json
  {
    "full_name": "Nusrat Jahan",
    "email": "nusrat@gmail.com",
    "phone": "+8801711223344",
    "location_id": 3,
    "sample_title": "Investigation into Local Drainage in Dhanmondi",
    "experience_bio": "2 years reporting experience."
  }
  ```

### `GET /api/v1/admin/journalist-applications` *(Admin Only)*
Returns all submitted applications.

### `POST /api/v1/admin/journalist-applications/{id}/approve` *(Admin Only)*
Approves an application, provisions a journalist user account, and seeds 100 starting points.

### `POST /api/v1/admin/journalist-applications/{id}/reject` *(Admin Only)*
Rejects an application.

---

## 7. Admin User Management API

### `GET /api/v1/users` *(Admin Only)*
Returns all registered system users with roles, points, and account status.

### `POST /api/v1/users` *(Admin Only)*
Directly creates a new user account.

### `POST /api/v1/users/status` *(Admin Only)*
Updates user account status (`active`, `suspended`, `banned`).

### `DELETE /api/v1/users/{id}` *(Admin Only)*
Permanently deletes a user account.

### `POST /api/v1/admin/flush-cache` *(Admin Only)*
Manually flushes all Redis caches.
