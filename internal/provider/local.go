package provider

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/orionnmm/pulse/internal/agent"
	"github.com/orionnmm/pulse/internal/metrics"
)

/*
* @author orion (o_o)
* LocalProvider that implements MetricsProvider
 */
type LocalProvider struct {
	agent *agent.Agent
}

func NewLocalProvider(a *agent.Agent) *LocalProvider {
	return &LocalProvider{
		agent: a,
	}
}

func (p *LocalProvider) Collect(ctx context.Context) (*metrics.SystemMetrics, error) {
	if p.agent == nil {
		return nil, fmt.Errorf("[ERROR] local provider: agent is nil")
	}
	result := p.agent.Collect(ctx)

	// Preserve successfully collected metrics,
	// even when individual collectors fail.
	if !result.HasErrors() {
		return &result.Metrics, nil
	}

	names := make([]string, 0, len(result.Errors))
	for name := range result.Errors {
		names = append(names, name)
	}

	sort.Strings(names)
	var errs []error

	for _, name := range names {
		errs = append(errs, fmt.Errorf(
			"%s collector: %w",
			name,
			result.Errors[name],
		))
	}

	return &result.Metrics, errors.Join(errs...)
}

var _ MetricsProvider = (*LocalProvider)(nil)
