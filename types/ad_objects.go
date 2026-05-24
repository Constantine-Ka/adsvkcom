package types

import "encoding/json"

// AdPlan represents an advertising campaign.
type AdPlan struct {
	ID                 int64           `json:"id"`
	Name               string          `json:"name"`
	Status             string          `json:"status,omitempty"`
	Created            string          `json:"created,omitempty"`
	Updated            string          `json:"updated,omitempty"`
	VKAdsStatus        json.RawMessage `json:"vkads_status,omitempty"`
	AutobiddingMode    string          `json:"autobidding_mode,omitempty"`
	BudgetLimit        json.Number     `json:"budget_limit,omitempty"`
	BudgetLimitDay     json.Number     `json:"budget_limit_day,omitempty"`
	DateStart          string          `json:"date_start,omitempty"`
	DateEnd            *string         `json:"date_end,omitempty"`
	MaxPrice           json.Number     `json:"max_price,omitempty"`
	Objective          string          `json:"objective,omitempty"`
	AdObjectID         int64           `json:"ad_object_id,omitempty"`
	AdObjectType       string          `json:"ad_object_type,omitempty"`
	EnableUTM          *bool           `json:"enable_utm,omitempty"`
	EnableOfflineGoals *bool           `json:"enable_offline_goals,omitempty"`
	PricelistID        *int32          `json:"pricelist_id,omitempty"`
}

// AdGroup represents an advertising group.
type AdGroup struct {
	ID              int64           `json:"id"`
	Name            string          `json:"name"`
	Status          string          `json:"status,omitempty"`
	PackageID       int             `json:"package_id,omitempty"`
	AdPlanID        int64           `json:"ad_plan_id,omitempty"`
	LastUpdated     string          `json:"last_updated,omitempty"`
	DateStart       string          `json:"date_start,omitempty"`
	DateEnd         *string         `json:"date_end,omitempty"`
	BudgetLimit     json.Number     `json:"budget_limit,omitempty"`
	BudgetLimitDay  json.Number     `json:"budget_limit_day,omitempty"`
	MaxPrice        json.Number     `json:"max_price,omitempty"`
	AutobiddingMode string          `json:"autobidding_mode,omitempty"`
	AgeRestrictions string          `json:"age_restrictions,omitempty"`
	Objective       string          `json:"objective,omitempty"`
	Targetings      json.RawMessage `json:"targetings,omitempty"`
	UTM             json.RawMessage `json:"utm,omitempty"`
	Banners         json.RawMessage `json:"banners,omitempty"`
	Delivery        json.RawMessage `json:"delivery,omitempty"`
}

// Banner represents an advertising banner/ad.
type Banner struct {
	ID         int64           `json:"id"`
	AdGroupID  int64           `json:"ad_group_id,omitempty"`
	Name       string          `json:"name,omitempty"`
	Status     string          `json:"status,omitempty"`
	Updated    string          `json:"updated,omitempty"`
	URLs       json.RawMessage `json:"urls,omitempty"`
	Content    json.RawMessage `json:"content,omitempty"`
	Textblocks json.RawMessage `json:"textblocks,omitempty"`
}
