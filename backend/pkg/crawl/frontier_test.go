package crawl

import "testing"

func TestCrawl_Frontier_PopsBreadthFirst(t *testing.T) {
	frontier := NewFrontier(2)
	frontier.Push("https://site.example/", 0)
	frontier.Push("https://site.example/a", 1)
	frontier.Push("https://site.example/b", 1)

	want := []Item{
		{URL: "https://site.example/", Depth: 0},
		{URL: "https://site.example/a", Depth: 1},
		{URL: "https://site.example/b", Depth: 1},
	}
	for _, expected := range want {
		item, ok := frontier.Pop()
		if !ok {
			t.Fatalf("Pop returned no item, want %+v", expected)
		}
		if item != expected {
			t.Errorf("Pop() = %+v, want %+v", item, expected)
		}
	}
}

func TestCrawl_Frontier_RefusesDuplicateURL(t *testing.T) {
	frontier := NewFrontier(2)
	frontier.Push("https://site.example/page", 1)
	frontier.Push("https://site.example/page", 1)

	if got := frontier.Len(); got != 1 {
		t.Errorf("Len() = %d, want 1 after a duplicate push", got)
	}
	if !frontier.Seen("https://site.example/page") {
		t.Error("Seen() = false for a queued URL, want true")
	}
}

func TestCrawl_Frontier_RefusesDepthPastLimit(t *testing.T) {
	frontier := NewFrontier(2)
	frontier.Push("https://site.example/too-deep", 3)

	if got := frontier.Len(); got != 0 {
		t.Errorf("Len() = %d, want 0 for a URL past maxDepth", got)
	}
	if frontier.Seen("https://site.example/too-deep") {
		t.Error("Seen() = true for a refused URL, want false")
	}

	frontier.Push("https://site.example/at-limit", 2)
	if got := frontier.Len(); got != 1 {
		t.Errorf("Len() = %d, want 1 for a URL at maxDepth", got)
	}
}

func TestCrawl_Frontier_TracksPendingItems(t *testing.T) {
	frontier := NewFrontier(1)
	frontier.Push("https://site.example/a", 0)
	frontier.Push("https://site.example/b", 1)

	if got := frontier.Len(); got != 2 {
		t.Errorf("Len() = %d, want 2", got)
	}

	if _, ok := frontier.Pop(); !ok {
		t.Fatal("Pop returned no item, want one")
	}
	if got := frontier.Len(); got != 1 {
		t.Errorf("Len() = %d after one pop, want 1", got)
	}

	if _, ok := frontier.Pop(); !ok {
		t.Fatal("Pop returned no item, want one")
	}
	if _, ok := frontier.Pop(); ok {
		t.Error("Pop returned an item from an empty frontier, want false")
	}
}
