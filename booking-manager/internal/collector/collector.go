package collector

import "context"

type Collector interface {
	UpdateProjects(ctx context.Context)
}
