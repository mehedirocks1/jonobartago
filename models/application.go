package models

import "time"

type JournalistApplication struct {
	ID                 int       `json:"id"`
	FullName           string    `json:"full_name"`
	Email              string    `json:"email"`
	Phone              string    `json:"phone"`
	LocationID         *int      `json:"location_id"`
	LocationName       string    `json:"location_name,omitempty"`
	SampleTitle        string    `json:"sample_title"`
	ExperienceBio      string    `json:"experience_bio"`
	Status             string    `json:"status"` // pending_thana, pending_district, pending_division, pending_admin, approved, rejected
	RejectionReason    string    `json:"rejection_reason,omitempty"`
	RejectedByName     string    `json:"rejected_by_name,omitempty"`
	ThanaApprovedBy    string    `json:"thana_approved_by,omitempty"`
	DistrictApprovedBy string    `json:"district_approved_by,omitempty"`
	DivisionApprovedBy string    `json:"division_approved_by,omitempty"`
	AdminApprovedBy    string    `json:"admin_approved_by,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
}

type CreateApplicationRequest struct {
	FullName      string `json:"full_name"`
	Email         string `json:"email"`
	Phone         string `json:"phone"`
	LocationID    *int   `json:"location_id"`
	SampleTitle   string `json:"sample_title"`
	ExperienceBio string `json:"experience_bio"`
}
