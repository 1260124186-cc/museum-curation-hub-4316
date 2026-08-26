package archive

import (
	"strings"
	"time"
)

type RightsStatus string

const (
	RightsOpen        RightsStatus = "open"
	RightsRestricted  RightsStatus = "restricted"
	RightsUnderReview RightsStatus = "under_review"
)

type RightsStatement struct {
	Status     RightsStatus `json:"status"`
	Holder     string       `json:"holder"`
	License    string       `json:"license"`
	ReviewedAt time.Time    `json:"reviewed_at"`
	ExpiresAt  *time.Time   `json:"expires_at,omitempty"`
}

func NewRightsStatement() RightsStatement { return RightsStatement{Status: RightsUnderReview} }

func (r *RightsStatement) SetOpen(license string, reviewedAt time.Time) error {
	if len(Compact(license)) < 4 {
		return Invalid("rights license", "must identify a usable license")
	}
	r.Status, r.Holder, r.License, r.ReviewedAt, r.ExpiresAt = RightsOpen, "", Compact(license), reviewedAt.UTC(), nil
	return nil
}

func (r *RightsStatement) SetRestricted(holder, reason string, expiresAt *time.Time, reviewedAt time.Time) error {
	if len(Compact(holder)) < 2 {
		return Invalid("rights holder", "must be named for restricted material")
	}
	if len(CleanNarrative(reason)) < 8 {
		return Invalid("rights reason", "must explain the restriction")
	}
	r.Status, r.Holder, r.License, r.ReviewedAt, r.ExpiresAt = RightsRestricted, Compact(holder), CleanNarrative(reason), reviewedAt.UTC(), expiresAt
	return nil
}

func (r RightsStatement) AllowsPublication(at time.Time) bool {
	if r.Status == RightsOpen {
		return true
	}
	if r.Status != RightsRestricted || r.ExpiresAt == nil {
		return false
	}
	return !at.UTC().Before(*r.ExpiresAt)
}

func (r RightsStatement) NeedsReview(at time.Time) bool {
	if r.ReviewedAt.IsZero() {
		return true
	}
	return at.UTC().Sub(r.ReviewedAt) > 365*24*time.Hour
}

func (r RightsStatement) DisplayLabel() string {
	if r.Status == RightsOpen {
		return "open: " + r.License
	}
	if r.Status == RightsRestricted {
		return "restricted: " + r.Holder
	}
	return "rights review pending"
}

func ParseRightsStatus(value string) (RightsStatus, bool) {
	result := RightsStatus(strings.ToLower(Compact(value)))
	return result, result == RightsOpen || result == RightsRestricted || result == RightsUnderReview
}
