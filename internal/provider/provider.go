package provider

import (
	"context"

	"github.com/orionnmm/pulse/internal/metrics"
)

/*
* @author orion (o_o)
* MetricsProvider provides system metrics to the TUI.
 */
type MetricsProvider interface {
	Collect(ctx context.Context) (*metrics.SystemMetrics, error)
}
