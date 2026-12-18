package checker

import (
	"context"
	"time"
)

func AsyncChecker(ctx context.Context, interval time.Duration) {

	ticker := time.NewTicker(interval)

	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				go healthEndpoint()
			}
		}
	}()
}
