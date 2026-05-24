package types

import "encoding/json"

// BaseMetrics holds common advertising statistics metrics.
type BaseMetrics struct {
	Shows  int64   `json:"shows"`
	Clicks int64   `json:"clicks"`
	Goals  int64   `json:"goals"`
	Spent  string  `json:"spent"`
	CPM    string  `json:"cpm"`
	CPC    string  `json:"cpc"`
	CPA    string  `json:"cpa"`
	CTR    float64 `json:"ctr"`
	CR     float64 `json:"cr"`
}

// StatisticsDayRow holds metrics for a single day.
type StatisticsDayRow struct {
	Date    string          `json:"date"`
	Base    *BaseMetrics    `json:"base,omitempty"`
	Events  json.RawMessage `json:"events,omitempty"`
	Uniques json.RawMessage `json:"uniques,omitempty"`
	Video   json.RawMessage `json:"video,omitempty"`
}

// StatisticsItem holds statistics for a single object.
type StatisticsItem struct {
	ID    int64              `json:"id"`
	Rows  []StatisticsDayRow `json:"rows,omitempty"`
	Total json.RawMessage    `json:"total,omitempty"`
}

// StatisticsResponse is the response from statistics endpoints (v2).
type StatisticsResponse struct {
	Items []StatisticsItem `json:"items"`
	Total json.RawMessage  `json:"total,omitempty"`
}

// StatisticsV3Response is the paginated statistics response (v3).
type StatisticsV3Response struct {
	Count  int              `json:"count"`
	Offset int              `json:"offset"`
	Limit  int              `json:"limit"`
	Items  []StatisticsItem `json:"items"`
	Total  json.RawMessage  `json:"total,omitempty"`
}

// FastStatResponse is the response from faststat endpoints.
type FastStatResponse struct {
	Items json.RawMessage `json:"items"`
}

// StatObjectType identifies the object type for statistics requests.
type StatObjectType string

const (
	StatObjectBanners   StatObjectType = "banners"
	StatObjectCampaigns StatObjectType = "campaigns"
	StatObjectUsers     StatObjectType = "users"
	StatObjectAdPlans   StatObjectType = "ad_plans"
	StatObjectAdGroups  StatObjectType = "ad_groups"
)

// StatPeriod identifies day vs summary statistics.
type StatPeriod string

const (
	StatPeriodDay     StatPeriod = "day"
	StatPeriodSummary StatPeriod = "summary"
)

// StatisticsRequest holds common statistics query parameters.
type StatisticsRequest struct {
	DateFrom    string
	DateTo      string
	IDs         []int64
	Metrics     string
	Attribution string
}

// StatisticsV3Request holds v3 statistics query parameters with pagination.
type StatisticsV3Request struct {
	StatisticsRequest
	IDsNE            []int64
	Fields           string
	BannerStatus     string
	BannerStatusNE   string
	CampaignStatus   string
	CampaignStatusNE string
	CampaignIDs      []int64
	CampaignIDsNE    []int64
	PackageIDs       []int64
	PackageIDsNE     []int64
	SortBy           string
	SortDirection    string
	Limit            int
	Offset           int
}

// AdGroupStatisticsRequest holds ad group statistics query parameters.
type AdGroupStatisticsRequest struct {
	StatisticsRequest
}

// FastStatRequest holds faststat query parameters.
type FastStatRequest struct {
	IDs []int64
}
