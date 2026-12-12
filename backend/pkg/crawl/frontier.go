package crawl

// Item is one queued URL and its distance from a seed.
type Item struct {
	URL   string
	Depth int
}

// Frontier is the breadth-first queue of one crawl. Push and Seen expect a
// canonical URL; the engine canonicalizes before it gets here, which is what
// makes deduplication exact.
type Frontier struct {
	maxDepth int
	seen     map[string]struct{}
	queue    []Item
	head     int
}

func NewFrontier(maxDepth int) *Frontier {
	return &Frontier{
		maxDepth: maxDepth,
		seen:     make(map[string]struct{}),
	}
}

func (f *Frontier) Push(url string, depth int) {
	if depth > f.maxDepth {
		return
	}
	if _, ok := f.seen[url]; ok {
		return
	}
	f.seen[url] = struct{}{}
	f.queue = append(f.queue, Item{URL: url, Depth: depth})
}

func (f *Frontier) Pop() (Item, bool) {
	if f.head >= len(f.queue) {
		return Item{}, false
	}
	item := f.queue[f.head]
	f.head++
	if f.head == len(f.queue) {
		f.queue = f.queue[:0]
		f.head = 0
	}
	return item, true
}

func (f *Frontier) Seen(url string) bool {
	_, ok := f.seen[url]
	return ok
}

// Len reports how many URLs are still queued.
func (f *Frontier) Len() int {
	return len(f.queue) - f.head
}
