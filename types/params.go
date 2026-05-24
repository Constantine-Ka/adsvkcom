package types

import (
	"net/url"
	"strconv"
	"time"

	"github.com/Constantine-Ka/adsvkcom/internal/query"
)

// ListAdPlansParams configures a ListAdPlans request.
type ListAdPlansParams struct {
	ListParams
	ID       int64
	IDs      []int64
	Status   string
	StatusNE string
	Statuses []string
}

func (p ListAdPlansParams) URLValues() url.Values {
	q := url.Values{}
	p.ListParams.Apply(q)
	query.SetInt(q, "_id", p.ID)
	query.SetInt64Slice(q, "_id__in", p.IDs)
	query.SetString(q, "_status", p.Status)
	query.SetString(q, "_status__ne", p.StatusNE)
	query.SetStringSlice(q, "_status__in", p.Statuses)
	return q
}

// GetAdPlanParams configures a GetAdPlan request.
type GetAdPlanParams struct {
	Fields []string
}

func (p GetAdPlanParams) URLValues() url.Values {
	q := url.Values{}
	if len(p.Fields) > 0 {
		q.Set("fields", query.JoinStrings(p.Fields))
	}
	return q
}

// ListAdGroupsParams configures a ListAdGroups request.
type ListAdGroupsParams struct {
	ListParams
	ID             int64
	IDs            []int64
	Status         string
	StatusNE       string
	Statuses       []string
	LastUpdatedGT  string
	LastUpdatedGTE string
	LastUpdatedLT  string
	LastUpdatedLTE string
}

func (p ListAdGroupsParams) URLValues() url.Values {
	q := url.Values{}
	p.ListParams.Apply(q)
	query.SetInt(q, "_id", p.ID)
	query.SetInt64Slice(q, "_id__in", p.IDs)
	query.SetString(q, "_status", p.Status)
	query.SetString(q, "_status__ne", p.StatusNE)
	query.SetStringSlice(q, "_status__in", p.Statuses)
	query.SetString(q, "_last_updated__gt", p.LastUpdatedGT)
	query.SetString(q, "_last_updated__gte", p.LastUpdatedGTE)
	query.SetString(q, "_last_updated__lt", p.LastUpdatedLT)
	query.SetString(q, "_last_updated__lte", p.LastUpdatedLTE)
	return q
}

// GetAdGroupParams configures a GetAdGroup request.
type GetAdGroupParams struct {
	Fields []string
}

func (p GetAdGroupParams) URLValues() url.Values {
	q := url.Values{}
	if len(p.Fields) > 0 {
		q.Set("fields", query.JoinStrings(p.Fields))
	}
	return q
}

// ListBannersParams configures a ListBanners request.
type ListBannersParams struct {
	ListParams
	ID              int64
	IDs             []int64
	AdGroupID       int64
	AdGroupIDs      []int64
	AdGroupStatus   string
	AdGroupStatusNE string
	AdGroupStatuses []string
	Status          string
	StatusNE        string
	Statuses        []string
	UpdatedGT       string
	UpdatedGTE      string
	UpdatedLT       string
	UpdatedLTE      string
	URL             string
	Textblock       string
}

func (p ListBannersParams) URLValues() url.Values {
	q := url.Values{}
	p.ListParams.Apply(q)
	query.SetInt(q, "_id", p.ID)
	query.SetInt64Slice(q, "_id__in", p.IDs)
	query.SetInt(q, "_ad_group_id", p.AdGroupID)
	query.SetInt64Slice(q, "_ad_group_id__in", p.AdGroupIDs)
	query.SetString(q, "_ad_group_status", p.AdGroupStatus)
	query.SetString(q, "_ad_group_status__ne", p.AdGroupStatusNE)
	query.SetStringSlice(q, "_ad_group_status__in", p.AdGroupStatuses)
	query.SetString(q, "_status", p.Status)
	query.SetString(q, "_status__ne", p.StatusNE)
	query.SetStringSlice(q, "_status__in", p.Statuses)
	query.SetString(q, "_updated__gt", p.UpdatedGT)
	query.SetString(q, "_updated__gte", p.UpdatedGTE)
	query.SetString(q, "_updated__lt", p.UpdatedLT)
	query.SetString(q, "_updated__lte", p.UpdatedLTE)
	query.SetString(q, "_url", p.URL)
	query.SetString(q, "_textblock", p.Textblock)
	return q
}

// GetBannerParams configures a GetBanner request.
type GetBannerParams struct {
	Fields []string
}

func (p GetBannerParams) URLValues() url.Values {
	q := url.Values{}
	if len(p.Fields) > 0 {
		q.Set("fields", query.JoinStrings(p.Fields))
	}
	return q
}

// ListRegionsParams configures a ListRegions request.
type ListRegionsParams struct {
	Flags  []string
	Fields []string
}

func (p ListRegionsParams) URLValues() url.Values {
	q := url.Values{}
	if len(p.Flags) > 0 {
		q.Set("_flags__in", query.JoinStrings(p.Flags))
	}
	if len(p.Fields) > 0 {
		q.Set("fields", query.JoinStrings(p.Fields))
	}
	return q
}

// GetTargetingsTreeParams configures a GetTargetingsTree request.
type GetTargetingsTreeParams struct {
	Targetings []string
}

func (p GetTargetingsTreeParams) URLValues() url.Values {
	q := url.Values{}
	if len(p.Targetings) > 0 {
		q.Set("targetings", query.JoinStrings(p.Targetings))
	}
	return q
}

// ListSegmentsParams configures a ListSegments request.
type ListSegmentsParams struct {
	ListParams
	ID         int64
	IDs        []int64
	Name       string
	NamePrefix string
}

func (p ListSegmentsParams) URLValues() url.Values {
	q := url.Values{}
	p.ListParams.Apply(q)
	query.SetInt(q, "_id", p.ID)
	query.SetInt64Slice(q, "_id__in", p.IDs)
	query.SetString(q, "_name", p.Name)
	query.SetString(q, "_name__startswith", p.NamePrefix)
	return q
}

// ListAgencyClientsParams configures a ListAgencyClients request.
type ListAgencyClientsParams struct {
	ListParams
	UserID       int64
	UserIDs      []int64
	Username     string
	Usernames    []string
	UserStatus   string
	UserStatusNE string
	UserStatuses []string
	Status       string
	StatusNE     string
	Statuses     []string
	Query        string
	IsVKAds      *bool
}

func (p ListAgencyClientsParams) URLValues() url.Values {
	q := url.Values{}
	p.ListParams.Apply(q)
	query.SetInt(q, "_user__id", p.UserID)
	query.SetInt64Slice(q, "_user__id__in", p.UserIDs)
	query.SetString(q, "_user__username", p.Username)
	query.SetStringSlice(q, "_user__username__in", p.Usernames)
	query.SetString(q, "_user__status", p.UserStatus)
	query.SetString(q, "_user__status__ne", p.UserStatusNE)
	query.SetStringSlice(q, "_user__status__in", p.UserStatuses)
	query.SetString(q, "_status", p.Status)
	query.SetString(q, "_status__ne", p.StatusNE)
	query.SetStringSlice(q, "_status__in", p.Statuses)
	query.SetString(q, "_q", p.Query)
	if p.IsVKAds != nil && *p.IsVKAds {
		q.Set("_is_vkads", "1")
	}
	return q
}

// ListLeadFormsParams configures a ListLeadForms request.
type ListLeadFormsParams struct {
	ListParams
	AdPlanIDs            []uint32
	AdGroupIDs           []uint32
	BannerIDs            []uint32
	Query                string
	GetActiveFormAdPlans bool
}

func (p ListLeadFormsParams) URLValues() url.Values {
	q := url.Values{}
	p.ListParams.Apply(q)
	query.SetIntSlice(q, "_ad_plan_ids__in", p.AdPlanIDs)
	query.SetIntSlice(q, "_ad_group_ids__in", p.AdGroupIDs)
	query.SetIntSlice(q, "_banner_ids__in", p.BannerIDs)
	query.SetString(q, "q", p.Query)
	query.SetBoolFlag(q, "get_active_form_ad_plans", p.GetActiveFormAdPlans)
	return q
}

// ListLeadsParams configures a ListLeads request.
type ListLeadsParams struct {
	ListParams
	FormIDs      []string
	AdPlanIDs    []uint32
	AdGroupIDs   []uint32
	BannerIDs    []uint32
	CreatedAtGTE *time.Time
	CreatedAtLTE *time.Time
}

func (p ListLeadsParams) URLValues() url.Values {
	q := url.Values{}
	p.ListParams.Apply(q)
	query.SetStringSlice(q, "_form_ids__in", p.FormIDs)
	query.SetIntSlice(q, "_ad_plan_ids__in", p.AdPlanIDs)
	query.SetIntSlice(q, "_ad_group_ids__in", p.AdGroupIDs)
	query.SetIntSlice(q, "_banner_ids__in", p.BannerIDs)
	query.SetTime(q, "_created_at__gte", p.CreatedAtGTE)
	query.SetTime(q, "_created_at__lte", p.CreatedAtLTE)
	return q
}

func (r StatisticsRequest) ApplyBase(q url.Values) {
	if r.DateFrom != "" {
		q.Set("date_from", r.DateFrom)
	}
	if r.DateTo != "" {
		q.Set("date_to", r.DateTo)
	}
	if len(r.IDs) > 0 {
		q.Set("id", query.JoinIDs(r.IDs))
	}
	if r.Metrics != "" {
		q.Set("metrics", r.Metrics)
	}
	if r.Attribution != "" {
		q.Set("attribution", r.Attribution)
	}
}

func (r StatisticsV3Request) URLValues() url.Values {
	q := url.Values{}
	r.StatisticsRequest.ApplyBase(q)
	if len(r.IDsNE) > 0 {
		q.Set("id_ne", query.JoinIDs(r.IDsNE))
	}
	query.SetString(q, "fields", r.Fields)
	query.SetString(q, "banner_status", r.BannerStatus)
	query.SetString(q, "banner_status_ne", r.BannerStatusNE)
	query.SetString(q, "campaign_status", r.CampaignStatus)
	query.SetString(q, "campaign_status_ne", r.CampaignStatusNE)
	query.SetInt64Slice(q, "campaign_id", r.CampaignIDs)
	query.SetInt64Slice(q, "campaign_id_ne", r.CampaignIDsNE)
	query.SetInt64Slice(q, "package_id", r.PackageIDs)
	query.SetInt64Slice(q, "package_id_ne", r.PackageIDsNE)
	query.SetString(q, "sort_by", r.SortBy)
	query.SetString(q, "d", r.SortDirection)
	if r.Limit > 0 {
		q.Set("limit", strconv.Itoa(r.Limit))
	}
	if r.Offset > 0 {
		q.Set("offset", strconv.Itoa(r.Offset))
	}
	return q
}

func (r FastStatRequest) URLValues() url.Values {
	q := url.Values{}
	if len(r.IDs) > 0 {
		q.Set("id", query.JoinIDs(r.IDs))
	}
	return q
}
