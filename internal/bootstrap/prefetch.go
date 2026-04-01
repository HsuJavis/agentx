package bootstrap

import (
	"context"
	"sync"

	"github.com/javis/agentx/internal/config"
)

// PrefetchResult holds the results of parallel prefetch operations.
type PrefetchResult struct {
	Config    *config.Config
	Workspace *WorkspaceContext
	Err       error
}

// RunPrefetch runs config loading and workspace discovery in parallel.
func RunPrefetch(ctx context.Context) *PrefetchResult {
	result := &PrefetchResult{}
	var wg sync.WaitGroup

	wg.Add(2)

	// Load config in parallel
	go func() {
		defer wg.Done()
		cfg, err := config.Load("")
		if err != nil {
			result.Err = err
			return
		}
		result.Config = &cfg
	}()

	// Discover workspace in parallel
	go func() {
		defer wg.Done()
		result.Workspace = DiscoverWorkspace()
	}()

	wg.Wait()
	return result
}
