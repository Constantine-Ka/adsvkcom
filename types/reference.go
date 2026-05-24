package types

// URLInfo is the response from resolving a URL.
type URLInfo struct {
	ID                  int64    `json:"id"`
	URLTypes            []string `json:"url_types"`
	URLObjectID         string   `json:"url_object_id"`
	Counters            []any    `json:"counters"`
	PreviewLink         *string  `json:"preview_link"`
	AppLink             *string  `json:"applink"`
	HasBadLanding       bool     `json:"has_bad_landing"`
	HasNonHTTSRedirects bool     `json:"has_nonhts_redirects"`
	HasMobileApp        bool     `json:"has_mobile_app"`
	MobileAppType       *string  `json:"mobile_app_type"`
	HasGoals            bool     `json:"has_goals"`
	HasPostbackTrackers bool     `json:"has_postback_trackers"`
	PostbackTrackers    []any    `json:"postback_trackers"`
}

// Region represents a geographic region.
type Region struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	ParentID int    `json:"parent_id"`
}

// RegionsResponse is the response from ListRegions.
type RegionsResponse struct {
	Count int      `json:"count"`
	Items []Region `json:"items"`
}

// TargetingTreeNode is a node in the targetings tree.
type TargetingTreeNode struct {
	ID         int                 `json:"id"`
	Name       string              `json:"name"`
	Synonyms   []string            `json:"synonyms,omitempty"`
	NoCheckbox bool                `json:"no_checkbox,omitempty"`
	Children   []TargetingTreeNode `json:"children"`
}

// TargetingsTreeResponse holds interest trees returned by GetTargetingsTree.
type TargetingsTreeResponse map[string][]TargetingTreeNode

// Segment is an audience remarketing segment.
type Segment struct {
	ID            int64    `json:"id"`
	Name          string   `json:"name"`
	PassCondition int      `json:"pass_condition"`
	Flags         []string `json:"flags,omitempty"`
	Created       string   `json:"created"`
	Updated       string   `json:"updated"`
}

// Package describes an advertising package.
type Package struct {
	ID                int      `json:"id"`
	Name              string   `json:"name"`
	Status            string   `json:"status"`
	Description       string   `json:"description"`
	Price             string   `json:"price"`
	MaxPricePerUnit   string   `json:"max_price_per_unit"`
	BannerFormatID    int      `json:"banner_format_id"`
	PricedEventType   int      `json:"priced_event_type"`
	PaidEventType     int      `json:"paid_event_type"`
	MaxUniqShowsLimit int      `json:"max_uniq_shows_limit"`
	URLType           *string  `json:"url_type"`
	Flags             []string `json:"flags"`
	Objective         []string `json:"objective"`
	RelatedPackageIDs []int    `json:"related_package_ids"`
	Created           string   `json:"created"`
	Updated           string   `json:"updated"`
}

// PackagesResponse is the response from ListPackages.
type PackagesResponse struct {
	Items []Package `json:"items"`
}
