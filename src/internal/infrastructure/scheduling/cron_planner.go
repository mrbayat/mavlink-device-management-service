package scheduling

import (
	"fmt"
	"sync"
	"time"

	"github.com/robfig/cron/v3"

	"mavlink-device-management-service/internal/domain/job"
)

// CronPlanner implements port.SchedulePlanner with a 5-field cron parser (+ descriptors).
type CronPlanner struct {
	parser cron.Parser
	cache  sync.Map
}

func NewCronPlanner() *CronPlanner {
	return &CronPlanner{
		parser: cron.NewParser(
			cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor,
		),
	}
}

func (p *CronPlanner) Next(s job.Schedule, after time.Time) (time.Time, bool, error) {
	if err := s.Validate(); err != nil {
		return time.Time{}, false, err
	}
	loc, err := s.Location()
	if err != nil {
		return time.Time{}, false, err
	}

	switch s.Type {
	case job.ScheduleTypeOneTime:
		if s.RunAt.After(after) {
			return s.RunAt.UTC(), true, nil
		}
		return time.Time{}, false, nil

	case job.ScheduleTypeCron:
		sched, err := p.schedule(s.CronExpression)
		if err != nil {
			return time.Time{}, false, err
		}
		next := sched.Next(after.In(loc))
		if next.IsZero() {
			return time.Time{}, false, nil
		}
		return next.UTC(), true, nil

	default:
		return time.Time{}, false, fmt.Errorf("%w: %q", job.ErrInvalidScheduleType, s.Type)
	}
}

func (p *CronPlanner) schedule(expr string) (cron.Schedule, error) {
	if cached, ok := p.cache.Load(expr); ok {
		return cached.(cron.Schedule), nil
	}
	sched, err := p.parser.Parse(expr)
	if err != nil {
		return nil, fmt.Errorf("%w: %q: %v", job.ErrInvalidCronExpression, expr, err)
	}
	p.cache.Store(expr, sched)
	return sched, nil
}
