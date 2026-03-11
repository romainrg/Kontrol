package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/kontrol-sh/kontrol/internal/models"
	"github.com/kontrol-sh/kontrol/internal/store"
)

// ErrNoEligibleHost is returned when no host matches the scheduling rules.
var ErrNoEligibleHost = errors.New("no eligible host found for scheduling")

// scoredHost pairs a host with a preference score for soft-rule evaluation.
type scoredHost struct {
	host  *models.Host
	score int
}

// Scheduler selects the best host for a new container based on scheduling
// rules and current load.
type Scheduler struct {
	store  store.Store
	logger zerolog.Logger
}

// NewScheduler creates a new Scheduler.
func NewScheduler(store store.Store, logger zerolog.Logger) *Scheduler {
	return &Scheduler{
		store:  store,
		logger: logger.With().Str("component", "scheduler").Logger(),
	}
}

// SelectHost picks the best host in the environment for a new container.
// If sidekickHostID is set the container must be co-located on that host.
func (s *Scheduler) SelectHost(
	ctx context.Context,
	envID uuid.UUID,
	rules []models.SchedulingRule,
	sidekickHostID *uuid.UUID,
) (*models.Host, error) {
	// Co-location shortcut: sidekick containers go on the same host as their
	// primary container.
	if sidekickHostID != nil {
		host, err := s.store.GetHost(ctx, *sidekickHostID)
		if err != nil {
			return nil, fmt.Errorf("getting sidekick host %s: %w", sidekickHostID, err)
		}
		if host.AgentState != models.AgentActive {
			return nil, fmt.Errorf("sidekick host %s is not active (state=%s): %w", sidekickHostID, host.AgentState, ErrNoEligibleHost)
		}
		return host, nil
	}

	hosts, err := s.store.ListActiveHosts(ctx, envID)
	if err != nil {
		return nil, fmt.Errorf("listing active hosts for env %s: %w", envID, err)
	}
	if len(hosts) == 0 {
		return nil, fmt.Errorf("env %s: %w", envID, ErrNoEligibleHost)
	}

	// Apply hard rules (must / must_not).
	filtered := s.filterByHardRules(hosts, rules)
	if len(filtered) == 0 {
		return nil, fmt.Errorf("all hosts eliminated by hard rules in env %s: %w", envID, ErrNoEligibleHost)
	}

	// Score by soft preferences (should / should_not).
	scored := s.scoreByPreferences(filtered, rules)

	// Among highest-scored hosts, pick the least loaded.
	host, err := s.leastLoaded(ctx, scored)
	if err != nil {
		return nil, fmt.Errorf("selecting least loaded host: %w", err)
	}

	s.logger.Debug().
		Str("env_id", envID.String()).
		Str("host_id", host.ID.String()).
		Str("host_name", host.Name).
		Msg("selected host for container placement")

	return host, nil
}

// filterByHardRules removes hosts that fail must / must_not constraints.
//
// Hard rules use:
//   - type=affinity  + operator==  → must (host must have the label)
//   - type=anti-affinity           → must_not (host must not have the label)
func (s *Scheduler) filterByHardRules(hosts []*models.Host, rules []models.SchedulingRule) []*models.Host {
	hardRules := make([]models.SchedulingRule, 0)
	for _, r := range rules {
		if isHardRule(r) {
			hardRules = append(hardRules, r)
		}
	}

	if len(hardRules) == 0 {
		return hosts
	}

	filtered := make([]*models.Host, 0, len(hosts))
	for _, h := range hosts {
		if s.passesHardRules(h, hardRules) {
			filtered = append(filtered, h)
		}
	}
	return filtered
}

// passesHardRules returns true if the host satisfies all hard scheduling rules.
func (s *Scheduler) passesHardRules(host *models.Host, rules []models.SchedulingRule) bool {
	for _, r := range rules {
		match := matchLabel(host, r.Field, r.Value)
		switch {
		case r.Type == "affinity" && r.Operator == "==":
			// must: label must match
			if !match {
				return false
			}
		case r.Type == "affinity" && r.Operator == "!=":
			// must_not via affinity != : label must NOT match
			if match {
				return false
			}
		case r.Type == "anti-affinity":
			// must_not: label must NOT match
			if match {
				return false
			}
		}
	}
	return true
}

// scoreByPreferences assigns scores to hosts based on soft rules (should /
// should_not). A matching "should" rule adds +1, a matching "should_not"
// subtracts 1.
func (s *Scheduler) scoreByPreferences(hosts []*models.Host, rules []models.SchedulingRule) []scoredHost {
	softRules := make([]models.SchedulingRule, 0)
	for _, r := range rules {
		if !isHardRule(r) {
			softRules = append(softRules, r)
		}
	}

	scored := make([]scoredHost, len(hosts))
	for i, h := range hosts {
		score := 0
		for _, r := range softRules {
			match := matchLabel(h, r.Field, r.Value)
			switch {
			case r.Type == "affinity" && match:
				score++
			case r.Type == "anti-affinity" && match:
				score--
			}
		}
		scored[i] = scoredHost{host: h, score: score}
	}

	// Sort descending by score.
	sort.Slice(scored, func(i, j int) bool {
		return scored[i].score > scored[j].score
	})

	return scored
}

// leastLoaded picks the host with the fewest running containers among the
// highest-scored candidates.
func (s *Scheduler) leastLoaded(ctx context.Context, scored []scoredHost) (*models.Host, error) {
	if len(scored) == 0 {
		return nil, ErrNoEligibleHost
	}

	// Collect all hosts sharing the top score.
	topScore := scored[0].score
	var candidates []scoredHost
	for _, sh := range scored {
		if sh.score < topScore {
			break
		}
		candidates = append(candidates, sh)
	}

	var best *models.Host
	bestCount := int(^uint(0) >> 1) // max int

	for _, c := range candidates {
		count, err := s.store.CountRunningContainersByHost(ctx, c.host.ID)
		if err != nil {
			s.logger.Warn().Err(err).
				Str("host_id", c.host.ID.String()).
				Msg("failed to count running containers, skipping host")
			continue
		}
		if count < bestCount {
			bestCount = count
			best = c.host
		}
	}

	if best == nil {
		return nil, ErrNoEligibleHost
	}

	return best, nil
}

// isHardRule returns true for rules that act as hard constraints (must /
// must_not). Hard affinity uses operator == or !=. Anti-affinity rules are
// always hard when their operator is == or !=.
func isHardRule(r models.SchedulingRule) bool {
	return r.Operator == "==" || r.Operator == "!="
}

// matchLabel checks whether the host's labels contain a matching key=value
// pair for the given field and value.
func matchLabel(host *models.Host, field, value string) bool {
	if host.Labels == nil {
		return false
	}

	var labels map[string]string
	if err := json.Unmarshal(host.Labels, &labels); err != nil {
		return false
	}

	v, ok := labels[field]
	return ok && v == value
}
