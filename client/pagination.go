package client

import "context"

// CollectAll fetches all pages by incrementing offset until all items are retrieved.
func CollectAll[T any](ctx context.Context, fetch func(ctx context.Context, offset int) (items []T, total int, err error)) ([]T, error) {
	var all []T
	offset := 0
	for {
		items, total, err := fetch(ctx, offset)
		if err != nil {
			return nil, err
		}
		all = append(all, items...)
		offset += len(items)
		if len(items) == 0 || offset >= total {
			break
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
	}
	return all, nil
}
