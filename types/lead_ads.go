package types

import "encoding/json"

// LeadForm represents a lead generation form.
type LeadForm struct {
	ID                  string          `json:"id"`
	Name                string          `json:"name"`
	Status              int             `json:"status"`
	Created             string          `json:"created"`
	Updated             string          `json:"updated"`
	LeadsCount          int             `json:"leads_count"`
	AdPlansCount        int             `json:"ad_plans_count"`
	AdPlanIDs           []uint32        `json:"ad_plan_ids,omitempty"`
	AdGroupIDs          []uint32        `json:"ad_group_ids,omitempty"`
	BannerIDs           []uint32        `json:"banner_ids,omitempty"`
	ActiveAdPlanIDs     []uint32        `json:"active_ad_plan_ids,omitempty"`
	NotificationActions []string        `json:"notification_actions,omitempty"`
	Logo                json.RawMessage `json:"logo,omitempty"`
	MainImage           json.RawMessage `json:"main_image,omitempty"`
}

// Lead represents a lead collected from a lead form.
type Lead struct {
	ID          string          `json:"id"`
	FormID      string          `json:"form_id"`
	FormName    string          `json:"form_name"`
	AdPlanID    uint32          `json:"ad_plan_id"`
	AdGroupID   uint32          `json:"ad_group_id"`
	BannerID    uint32          `json:"banner_id"`
	CreatedAt   string          `json:"created_at"`
	ContactInfo LeadContactInfo `json:"contact_info"`
	Answers     []LeadAnswer    `json:"answers"`
}

// LeadContactInfo holds contact details for a lead.
type LeadContactInfo struct {
	FirstName          *string `json:"first_name"`
	Email              *string `json:"email"`
	Phone              *string `json:"phone"`
	BirthDate          *string `json:"birth_date"`
	City               *string `json:"city"`
	SocialMediaProfile *string `json:"social_media_profile"`
}

// LeadAnswer is an answer to a lead form question.
type LeadAnswer struct {
	BlockID       string             `json:"block_id"`
	QuestionText  string             `json:"question_text"`
	AnswerOptions []LeadAnswerOption `json:"answer_options"`
	AnswerText    string             `json:"answer_text"`
}

// LeadAnswerOption is a selected answer option.
type LeadAnswerOption struct {
	Text string `json:"text"`
}
