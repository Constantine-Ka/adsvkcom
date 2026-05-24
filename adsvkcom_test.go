package adsvkcom_test

import (
	"context"
	"testing"

	"github.com/Constantine-Ka/adsvkcom"
)

func TestRootPackageReexport(t *testing.T) {
	var _ adsvkcom.Client
	var _ adsvkcom.AdPlan
	var _ adsvkcom.ListAdPlansParams

	c := adsvkcom.NewClient("token", adsvkcom.WithBaseURL("http://example.com"))
	if c == nil {
		t.Fatal("NewClient returned nil")
	}

	_, err := adsvkcom.CollectAll(context.Background(), func(ctx context.Context, offset int) ([]adsvkcom.Lead, int, error) {
		return nil, 0, nil
	})
	if err != nil {
		t.Fatalf("CollectAll: %v", err)
	}
}
