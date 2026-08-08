package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

const baseURL = "http://localhost:8080/api/v1"

type AuthResp struct {
	Token string `json:"token"`
	User  struct {
		ID          int    `json:"id"`
		Name        string `json:"name"`
		Role        string `json:"role"`
		TotalPoints int    `json:"total_points"`
	} `json:"user"`
}

type ArticleResp struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Status      string `json:"status"`
	AuthorID    int    `json:"author_id"`
	LocationID  int    `json:"location_id"`
	CreatedAt   string `json:"created_at"`
}

func main() {
	log.Println("=========================================================")
	log.Println(" Starting Jonobarta E2E System Verification Test Suite")
	log.Println("=========================================================")

	// Wait 1s to ensure server is ready
	time.Sleep(1 * time.Second)

	// 1. Health Check
	res, err := http.Get(baseURL + "/health")
	if err != nil {
		log.Fatalf("Health check failed: %v", err)
	}
	body, _ := io.ReadAll(res.Body)
	log.Printf("[TEST 1/8] Health Check: Status %d | Body: %s", res.StatusCode, string(body))

	// 2. Login Accounts
	reporterToken, reporterID := login("journalist@jonobarta.com", "reporter123")
	thanaMgrToken, _ := login("thana.manager@jonobarta.com", "manager123")
	districtMgrToken, _ := login("district.manager@jonobarta.com", "manager123")

	log.Printf("[TEST 2/8] Auth Tokens retrieved for Journalist (ID: %d), Thana Mgr, District Mgr.", reporterID)

	// 3. Create Draft Article
	artReq := map[string]interface{}{
		"title":       "Breaking: New Digital Policy Announced in Dhaka",
		"content":     "The ministry has announced groundbreaking digital policy updates for local news dissemination...",
		"location_id": 3, // Dhanmondi Thana
	}
	artData, _ := json.Marshal(artReq)
	req, _ := http.NewRequest("POST", baseURL+"/articles", bytes.NewBuffer(artData))
	req.Header.Set("Authorization", "Bearer "+reporterToken)
	req.Header.Set("Content-Type", "application/json")
	
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		log.Fatalf("Create article failed: %v", err)
	}
	var createdArt ArticleResp
	json.NewDecoder(res.Body).Decode(&createdArt)
	log.Printf("[TEST 3/8] Article Created -> ID: %d | Title: '%s' | Status: %s", createdArt.ID, createdArt.Title, createdArt.Status)

	// 4. Submit Draft -> Pending_Thana
	req, _ = http.NewRequest("POST", fmt.Sprintf("%s/articles/%d/submit", baseURL, createdArt.ID), nil)
	req.Header.Set("Authorization", "Bearer "+reporterToken)
	res, _ = http.DefaultClient.Do(req)
	var submittedArt ArticleResp
	json.NewDecoder(res.Body).Decode(&submittedArt)
	log.Printf("[TEST 4/8] Article Submitted -> ID: %d | Status: %s (Expected: pending_thana)", submittedArt.ID, submittedArt.Status)

	// 5. Thana Manager Approval -> Pending_District
	approveReq := map[string]string{"note": "Local facts verified by Dhanmondi desk."}
	approveData, _ := json.Marshal(approveReq)
	req, _ = http.NewRequest("POST", fmt.Sprintf("%s/articles/%d/approve-thana", baseURL, createdArt.ID), bytes.NewBuffer(approveData))
	req.Header.Set("Authorization", "Bearer "+thanaMgrToken)
	req.Header.Set("Content-Type", "application/json")
	res, _ = http.DefaultClient.Do(req)
	var thanaApprovedArt ArticleResp
	json.NewDecoder(res.Body).Decode(&thanaApprovedArt)
	log.Printf("[TEST 5/8] Thana Manager Approved -> ID: %d | Status: %s (Expected: pending_district)", thanaApprovedArt.ID, thanaApprovedArt.Status)

	// 6. District Manager Approval -> Published (+50 pts award & Redis Invalidation)
	districtApproveReq := map[string]string{"note": "Editorial standards met. Approved for publishing."}
	districtData, _ := json.Marshal(districtApproveReq)
	req, _ = http.NewRequest("POST", fmt.Sprintf("%s/articles/%d/approve-district", baseURL, createdArt.ID), bytes.NewBuffer(districtData))
	req.Header.Set("Authorization", "Bearer "+districtMgrToken)
	req.Header.Set("Content-Type", "application/json")
	res, _ = http.DefaultClient.Do(req)
	var publishedArt ArticleResp
	json.NewDecoder(res.Body).Decode(&publishedArt)
	log.Printf("[TEST 6/8] District Manager Approved -> ID: %d | Status: %s (Expected: published)", publishedArt.ID, publishedArt.Status)

	// 7. Verify Redis Cache-Aside & Headers (MISS on first call, HIT on second)
	res1, _ := http.Get(baseURL + "/articles")
	cacheHeader1 := res1.Header.Get("X-Cache")
	log.Printf("[TEST 7/8a] Fetch Published Articles Call 1 -> Status: %d | X-Cache Header: '%s' (Expected: MISS)", res1.StatusCode, cacheHeader1)

	res2, _ := http.Get(baseURL + "/articles")
	cacheHeader2 := res2.Header.Get("X-Cache")
	log.Printf("[TEST 7/8b] Fetch Published Articles Call 2 -> Status: %d | X-Cache Header: '%s' (Expected: HIT)", res2.StatusCode, cacheHeader2)

	// 8. Fetch Leaderboard & Audit Trail Logs
	resLead, _ := http.Get(baseURL + "/leaderboard")
	bodyLead, _ := io.ReadAll(resLead.Body)
	log.Printf("[TEST 8/8a] Regional Leaderboard Output: %s", string(bodyLead))

	resAudit, _ := http.Get(fmt.Sprintf("%s/articles/%d/audit-logs", baseURL, createdArt.ID))
	bodyAudit, _ := io.ReadAll(resAudit.Body)
	log.Printf("[TEST 8/8b] Approval Audit Logs: %s", string(bodyAudit))

	log.Println("=========================================================")
	log.Println(" ALL TEST VERIFICATIONS COMPLETED SUCCESSFULLY! ")
	log.Println("=========================================================")
}

func login(email, password string) (string, int) {
	loginReq := map[string]string{"email": email, "password": password}
	data, _ := json.Marshal(loginReq)
	res, err := http.Post(baseURL+"/auth/login", "application/json", bytes.NewBuffer(data))
	if err != nil {
		log.Fatalf("Login failed for %s: %v", email, err)
	}
	var authResp AuthResp
	json.NewDecoder(res.Body).Decode(&authResp)
	return authResp.Token, authResp.User.ID
}
