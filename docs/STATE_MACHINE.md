# Jonobarta Article State Machine & Workflow Specification

## 1. Article Lifecycle States

Every news article transitions through a strict, transaction-safe State Machine:

```
               +----------+
               |  DRAFT   | (Public Journalist creates formatted article)
               +----+-----+
                    |
                    v Submit
           +----------------+
           | PENDING_THANA  | (Thana Manager verifies local facts)
           +----+------+----+
                |      |
        Approve |      | Reject
                v      v
        +---------------+   +----------+
        |PENDING_DISTRICT|  | REJECTED |
        +-------+-------+   +----------+
                |
        Approve | (District Manager approves & awards +50 points)
                v
          +-----------+
          | PUBLISHED | (Visible on Next.js public website & cached in Redis)
          +-----------+
```

---

## 2. State Machine Rules & Roles

1. **`draft` $\rightarrow$ `pending_thana`**:
   - Triggered by Journalist submitting their article.
   - Audited with note: `"Submitted to Thana Manager"`.

2. **`pending_thana` $\rightarrow$ `pending_district`**:
   - Triggered by Thana Manager with matching `location_id`.
   - Audited with note: `"Local facts verified by Thana desk."`

3. **`pending_district` $\rightarrow$ `published`**:
   - Triggered by District Manager with matching parent location.
   - Automatically executes transaction-safe point award: `user.total_points += 50`.
   - Records transaction in `gamification_ledgers`.
   - Invalidates Redis news & leaderboard cache.

4. **Admin Direct Override (`*` $\rightarrow$ `published`)**:
   - Admin can publish any article directly from the Supreme Admin Desk (`http://localhost:8080`).
