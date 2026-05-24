// Package adsvkcom provides a read-only Go client for the VK Ads API (ads.vk.com).
//
// Create a client with a Bearer access token:
//
//	c := adsvkcom.NewClient(os.Getenv("VK_ADS_TOKEN"))
//	plans, err := c.ListAdPlans(ctx, adsvkcom.ListAdPlansParams{...})
package adsvkcom

import (
	"context"

	sdk "github.com/Constantine-Ka/adsvkcom/client"
	"github.com/Constantine-Ka/adsvkcom/types"
)

// Client is a read-only HTTP client for the VK Ads API.
type Client = sdk.Client

// Option configures a Client.
type Option = sdk.Option

// APIError represents an error response from the VK Ads API.
type APIError = sdk.APIError

// FieldError describes a validation error on a specific field.
type FieldError = sdk.FieldError

// NewClient creates a client that sends the access token as Bearer on every request.
func NewClient(accessToken string, opts ...Option) *Client {
	return sdk.New(accessToken, opts...)
}

// WithHTTPClient sets a custom HTTP client.
var WithHTTPClient = sdk.WithHTTPClient

// WithBaseURL overrides the API base URL.
var WithBaseURL = sdk.WithBaseURL

// CollectAll fetches all pages by incrementing offset.
func CollectAll[T any](ctx context.Context, fetch func(ctx context.Context, offset int) (items []T, total int, err error)) ([]T, error) {
	return sdk.CollectAll(ctx, fetch)
}

// Common list types.
type (
	ListParams  = types.ListParams
	ListResponse[T any] = types.ListResponse[T]
)

// Entity types.
type (
	AdPlan                 = types.AdPlan
	AdGroup                = types.AdGroup
	Banner                 = types.Banner
	URLInfo                = types.URLInfo
	Region                 = types.Region
	RegionsResponse        = types.RegionsResponse
	TargetingTreeNode      = types.TargetingTreeNode
	TargetingsTreeResponse = types.TargetingsTreeResponse
	Segment                = types.Segment
	Package                = types.Package
	PackagesResponse       = types.PackagesResponse
	User                   = types.User
	AgencyClient           = types.AgencyClient
	AgencyClientUser       = types.AgencyClientUser
	LeadForm               = types.LeadForm
	Lead                   = types.Lead
	LeadContactInfo        = types.LeadContactInfo
	LeadAnswer             = types.LeadAnswer
	LeadAnswerOption       = types.LeadAnswerOption
	BaseMetrics            = types.BaseMetrics
	StatisticsDayRow       = types.StatisticsDayRow
	StatisticsItem         = types.StatisticsItem
	StatisticsResponse     = types.StatisticsResponse
	StatisticsV3Response   = types.StatisticsV3Response
	FastStatResponse       = types.FastStatResponse
)

// StatObjectType and StatPeriod constants.
type (
	StatObjectType = types.StatObjectType
	StatPeriod     = types.StatPeriod
)

const (
	StatObjectBanners   = types.StatObjectBanners
	StatObjectCampaigns = types.StatObjectCampaigns
	StatObjectUsers     = types.StatObjectUsers
	StatObjectAdPlans   = types.StatObjectAdPlans
	StatObjectAdGroups  = types.StatObjectAdGroups
	StatPeriodDay       = types.StatPeriodDay
	StatPeriodSummary   = types.StatPeriodSummary
)

// Request parameter types.
type (
	ListAdPlansParams        = types.ListAdPlansParams
	GetAdPlanParams            = types.GetAdPlanParams
	ListAdGroupsParams         = types.ListAdGroupsParams
	GetAdGroupParams           = types.GetAdGroupParams
	ListBannersParams          = types.ListBannersParams
	GetBannerParams            = types.GetBannerParams
	ListRegionsParams          = types.ListRegionsParams
	GetTargetingsTreeParams    = types.GetTargetingsTreeParams
	ListSegmentsParams         = types.ListSegmentsParams
	ListAgencyClientsParams    = types.ListAgencyClientsParams
	ListLeadFormsParams        = types.ListLeadFormsParams
	ListLeadsParams            = types.ListLeadsParams
	StatisticsRequest          = types.StatisticsRequest
	StatisticsV3Request        = types.StatisticsV3Request
	AdGroupStatisticsRequest   = types.AdGroupStatisticsRequest
	FastStatRequest            = types.FastStatRequest
)
