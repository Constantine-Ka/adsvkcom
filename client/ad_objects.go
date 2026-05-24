package client

import (
	"context"
	"fmt"
	"net/url"

	"github.com/Constantine-Ka/adsvkcom/types"
)

func (c *Client) ResolveURL(ctx context.Context, rawURL string) (*types.URLInfo, error) {
	q := url.Values{}
	q.Set("url", rawURL)
	var info types.URLInfo
	if err := c.doGet(ctx, "/api/v1/urls/", q, &info); err != nil {
		return nil, err
	}
	return &info, nil
}

func (c *Client) ListAdPlans(ctx context.Context, params types.ListAdPlansParams) (*types.ListResponse[types.AdPlan], error) {
	var resp types.ListResponse[types.AdPlan]
	if err := c.doGet(ctx, "/api/v2/ad_plans.json", params.URLValues(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) GetAdPlan(ctx context.Context, id int64, params types.GetAdPlanParams) (*types.AdPlan, error) {
	var plan types.AdPlan
	path := fmt.Sprintf("/api/v2/ad_plans/%d.json", id)
	if err := c.doGet(ctx, path, params.URLValues(), &plan); err != nil {
		return nil, err
	}
	return &plan, nil
}

func (c *Client) ListAllAdPlans(ctx context.Context, params types.ListAdPlansParams) ([]types.AdPlan, error) {
	if params.Limit == 0 {
		params.Limit = 100
	}
	return CollectAll(ctx, func(ctx context.Context, offset int) ([]types.AdPlan, int, error) {
		params.Offset = offset
		resp, err := c.ListAdPlans(ctx, params)
		if err != nil {
			return nil, 0, err
		}
		return resp.Items, resp.Count, nil
	})
}

func (c *Client) ListAdGroups(ctx context.Context, params types.ListAdGroupsParams) (*types.ListResponse[types.AdGroup], error) {
	var resp types.ListResponse[types.AdGroup]
	if err := c.doGet(ctx, "/api/v2/ad_groups.json", params.URLValues(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) GetAdGroup(ctx context.Context, id int64, params types.GetAdGroupParams) (*types.AdGroup, error) {
	var group types.AdGroup
	path := fmt.Sprintf("/api/v2/ad_groups/%d.json", id)
	if err := c.doGet(ctx, path, params.URLValues(), &group); err != nil {
		return nil, err
	}
	return &group, nil
}

func (c *Client) ListAllAdGroups(ctx context.Context, params types.ListAdGroupsParams) ([]types.AdGroup, error) {
	if params.Limit == 0 {
		params.Limit = 100
	}
	return CollectAll(ctx, func(ctx context.Context, offset int) ([]types.AdGroup, int, error) {
		params.Offset = offset
		resp, err := c.ListAdGroups(ctx, params)
		if err != nil {
			return nil, 0, err
		}
		return resp.Items, resp.Count, nil
	})
}

func (c *Client) ListBanners(ctx context.Context, params types.ListBannersParams) (*types.ListResponse[types.Banner], error) {
	var resp types.ListResponse[types.Banner]
	if err := c.doGet(ctx, "/api/v2/banners.json", params.URLValues(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) GetBanner(ctx context.Context, id int64, params types.GetBannerParams) (*types.Banner, error) {
	var banner types.Banner
	path := fmt.Sprintf("/api/v2/banners/%d.json", id)
	if err := c.doGet(ctx, path, params.URLValues(), &banner); err != nil {
		return nil, err
	}
	return &banner, nil
}

func (c *Client) ListAllBanners(ctx context.Context, params types.ListBannersParams) ([]types.Banner, error) {
	if params.Limit == 0 {
		params.Limit = 100
	}
	return CollectAll(ctx, func(ctx context.Context, offset int) ([]types.Banner, int, error) {
		params.Offset = offset
		resp, err := c.ListBanners(ctx, params)
		if err != nil {
			return nil, 0, err
		}
		return resp.Items, resp.Count, nil
	})
}
