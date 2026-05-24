package client

import (
	"context"

	"github.com/Constantine-Ka/adsvkcom/types"
)

func (c *Client) ListRegions(ctx context.Context, params types.ListRegionsParams) (*types.RegionsResponse, error) {
	var resp types.RegionsResponse
	if err := c.doGet(ctx, "/api/v2/regions.json", params.URLValues(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) GetTargetingsTree(ctx context.Context, params types.GetTargetingsTreeParams) (types.TargetingsTreeResponse, error) {
	var resp []types.TargetingsTreeResponse
	if err := c.doGet(ctx, "/api/v2/targetings_tree.json", params.URLValues(), &resp); err != nil {
		return nil, err
	}
	if len(resp) == 0 {
		return types.TargetingsTreeResponse{}, nil
	}
	return resp[0], nil
}

func (c *Client) ListSegments(ctx context.Context, params types.ListSegmentsParams) (*types.ListResponse[types.Segment], error) {
	var resp types.ListResponse[types.Segment]
	if err := c.doGet(ctx, "/api/v2/remarketing/segments.json", params.URLValues(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) ListPackages(ctx context.Context) (*types.PackagesResponse, error) {
	var resp types.PackagesResponse
	if err := c.doGet(ctx, "/api/v2/packages.json", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) GetUser(ctx context.Context) (*types.User, error) {
	var user types.User
	if err := c.doGet(ctx, "/api/v3/user.json", nil, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (c *Client) ListAgencyClients(ctx context.Context, params types.ListAgencyClientsParams) (*types.ListResponse[types.AgencyClient], error) {
	var resp types.ListResponse[types.AgencyClient]
	if err := c.doGet(ctx, "/api/v2/agency/clients.json", params.URLValues(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) ListLeadForms(ctx context.Context, params types.ListLeadFormsParams) (*types.ListResponse[types.LeadForm], error) {
	var resp types.ListResponse[types.LeadForm]
	if err := c.doGet(ctx, "/api/v1/lead_ads/lead_forms.json", params.URLValues(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) ListLeads(ctx context.Context, params types.ListLeadsParams) (*types.ListResponse[types.Lead], error) {
	var resp types.ListResponse[types.Lead]
	if err := c.doGet(ctx, "/api/v1/lead_ads/leads.json", params.URLValues(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) ListAllLeads(ctx context.Context, params types.ListLeadsParams) ([]types.Lead, error) {
	if params.Limit == 0 {
		params.Limit = 50
	}
	return CollectAll(ctx, func(ctx context.Context, offset int) ([]types.Lead, int, error) {
		params.Offset = offset
		resp, err := c.ListLeads(ctx, params)
		if err != nil {
			return nil, 0, err
		}
		return resp.Items, resp.Count, nil
	})
}
