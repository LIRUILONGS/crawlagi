package crawl

import "testing"

func TestCrawl_Budget_NormalizeFillsDefaults(t *testing.T) {
	got := Budget{}.Normalize()

	if got.MaxDepth != 3 {
		t.Errorf("MaxDepth = %d, want 3", got.MaxDepth)
	}
	if got.MaxPages != 100 {
		t.Errorf("MaxPages = %d, want 100", got.MaxPages)
	}
	if got.DelayMS != 1000 {
		t.Errorf("DelayMS = %d, want 1000", got.DelayMS)
	}
}

func TestCrawl_Budget_NormalizeClampsOutOfRange(t *testing.T) {
	tests := []struct {
		name string
		in   Budget
		want Budget
	}{
		{
			name: "pages above the runaway ceiling",
			in:   Budget{MaxPages: 5000},
			want: Budget{MaxDepth: 3, MaxPages: 1000, DelayMS: 1000},
		},
		{
			name: "pages zero means default",
			in:   Budget{MaxPages: 0},
			want: Budget{MaxDepth: 3, MaxPages: 100, DelayMS: 1000},
		},
		{
			name: "depth above the runaway ceiling",
			in:   Budget{MaxDepth: 99, MaxPages: 1, DelayMS: 500},
			want: Budget{MaxDepth: 10, MaxPages: 1, DelayMS: 500},
		},
		{
			name: "depth below floor",
			in:   Budget{MaxDepth: -3, MaxPages: 1, DelayMS: 500},
			want: Budget{MaxDepth: 1, MaxPages: 1, DelayMS: 500},
		},
		{
			name: "delay below floor",
			in:   Budget{MaxDepth: 1, MaxPages: 1, DelayMS: 10},
			want: Budget{MaxDepth: 1, MaxPages: 1, DelayMS: 500},
		},
		{
			name: "delay zero means default",
			in:   Budget{MaxDepth: 1, MaxPages: 1, DelayMS: 0},
			want: Budget{MaxDepth: 1, MaxPages: 1, DelayMS: 1000},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := test.in.Normalize()
			if got != test.want {
				t.Errorf("Normalize() = %+v, want %+v", got, test.want)
			}
		})
	}
}

func TestCrawl_Budget_NormalizeKeepsDisabledFlags(t *testing.T) {
	got := Budget{MaxDepth: 1, MaxPages: 1, DelayMS: 500, SameHost: false, RespectRobots: false}.Normalize()

	if got.SameHost {
		t.Error("SameHost = true after Normalize, want the explicit false to survive")
	}
	if got.RespectRobots {
		t.Error("RespectRobots = true after Normalize, want the explicit false to survive")
	}
}
