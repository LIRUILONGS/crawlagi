package crawl

const (
	defaultMaxDepth = 2
	minMaxDepth     = 1
	maxMaxDepth     = 5

	defaultMaxPages = 25
	minMaxPages     = 1
	maxMaxPages     = 200

	defaultDelayMS = 1000
	minDelayMS     = 500
)

// Budget is the set of limits a crawl actually runs under.
type Budget struct {
	MaxDepth      int // 1..5, default 2
	MaxPages      int // 1..200, default 25
	DelayMS       int // milliseconds between requests to one host, at least 500, default 1000
	SameHost      bool
	RespectRobots bool
}

// Normalize fills unset numerics with their defaults and clamps them into range.
// The booleans carry no unset state of their own, so Request decodes them from
// pointers before calling this; an explicit false therefore survives.
func (b Budget) Normalize() Budget {
	if b.MaxDepth == 0 {
		b.MaxDepth = defaultMaxDepth
	}
	b.MaxDepth = clampInt(b.MaxDepth, minMaxDepth, maxMaxDepth)

	if b.MaxPages == 0 {
		b.MaxPages = defaultMaxPages
	}
	b.MaxPages = clampInt(b.MaxPages, minMaxPages, maxMaxPages)

	if b.DelayMS == 0 {
		b.DelayMS = defaultDelayMS
	}
	if b.DelayMS < minDelayMS {
		b.DelayMS = minDelayMS
	}

	return b
}

func clampInt(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}
