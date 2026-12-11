package agent

import (
	"time"

	"github.com/orionnmm/pulse/internal/metrics"
)

/*
* @author orion (o_o)
* `CollectionResult` represents one collection cycle.
* `Metrics` contains the successful results.
* `Errors` contains failures identified by collector name.
 */
type CollectionResult struct {
	Metrics     metrics.SystemMatrics
	Errors      map[string]error
	CollectedAt time.Time
}

// HasErrors reports whether any collector failed.
func (r *CollectionResult) HasErrors() bool {
	return len(r.Errors) > 0
}
