package types

import (
	"net/url"
	"strconv"
	"strings"
)

// ListParams holds common list query parameters.
type ListParams struct {
	Limit   int
	Offset  int
	Fields  []string
	Sorting string
}

func (p ListParams) Apply(q url.Values) {
	if p.Limit > 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.Offset > 0 {
		q.Set("offset", strconv.Itoa(p.Offset))
	}
	if len(p.Fields) > 0 {
		q.Set("fields", strings.Join(p.Fields, ","))
	}
	if p.Sorting != "" {
		q.Set("sorting", p.Sorting)
	}
}

// ListResponse is a paginated API list response.
type ListResponse[T any] struct {
	Count  int `json:"count"`
	Offset int `json:"offset"`
	Limit  int `json:"limit"`
	Items  []T `json:"items"`
}
