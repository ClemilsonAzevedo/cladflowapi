package recurrence

import (
	"sort"
	"strings"
	"time"

	"github.com/teambition/rrule-go"
)

// Expander expands an RRULE string and/or comma-separated RDATE list into
// concrete occurrence start times within a [from, to] window.
type Expander struct{}

func New() *Expander { return &Expander{} }

// Expand returns the start times of every occurrence in [from, to] (inclusive).
//   - rule:  RRULE string (e.g. "FREQ=WEEKLY;BYDAY=MO,WE"), nil/empty if none
//   - dates: comma-separated RFC3339 timestamps for ad-hoc occurrences, nil/empty if none
//   - dtstart: anchor used by RRULE (typically the template's StartsAt)
func (Expander) Expand(rule, dates *string, dtstart, from, to time.Time) ([]time.Time, error) {
	seen := make(map[int64]struct{})
	out := make([]time.Time, 0, 16)

	push := func(t time.Time) {
		key := t.Unix()
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		out = append(out, t)
	}

	if rule != nil && strings.TrimSpace(*rule) != "" {
		opt, err := rrule.StrToROption(strings.TrimSpace(*rule))
		if err != nil {
			return nil, err
		}
		opt.Dtstart = dtstart
		r, err := rrule.NewRRule(*opt)
		if err != nil {
			return nil, err
		}
		for _, t := range r.Between(from, to, true) {
			push(t)
		}
	}

	if dates != nil && strings.TrimSpace(*dates) != "" {
		for _, raw := range strings.Split(*dates, ",") {
			s := strings.TrimSpace(raw)
			if s == "" {
				continue
			}
			t, err := time.Parse(time.RFC3339, s)
			if err != nil {
				return nil, err
			}
			if (t.Equal(from) || t.After(from)) && (t.Equal(to) || t.Before(to)) {
				push(t)
			}
		}
	}

	sort.Slice(out, func(i, j int) bool { return out[i].Before(out[j]) })
	return out, nil
}
