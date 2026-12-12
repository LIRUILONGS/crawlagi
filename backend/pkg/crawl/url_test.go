package crawl

import (
	"errors"
	"testing"
)

func TestCrawl_Canonicalize_DropsTrackingParametersAndFragment(t *testing.T) {
	raw := "https://Example.COM/articles/AI?utm_source=newsletter&utm_medium=email&fbclid=abc&id=7#section-2"

	got, err := Canonicalize(raw, "")
	if err != nil {
		t.Fatalf("Canonicalize: %v", err)
	}

	const want = "https://example.com/articles/AI?id=7"
	if got != want {
		t.Errorf("Canonicalize() = %q, want %q", got, want)
	}
}

func TestCrawl_Canonicalize_ResolvesAndNormalizesParts(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		base    string
		want    string
		wantErr error
	}{
		{
			name: "relative against base",
			raw:  "../b?z=1&a=2",
			base: "https://example.com/dir/page",
			want: "https://example.com/b?a=2&z=1",
		},
		{
			name: "default port and root slash",
			raw:  "HTTPS://Example.com:443/",
			want: "https://example.com",
		},
		{
			name: "non-root trailing slash survives",
			raw:  "https://example.com/a/",
			want: "https://example.com/a/",
		},
		{
			name: "escaped path survives",
			raw:  "https://example.com/a%20b",
			want: "https://example.com/a%20b",
		},
		{
			name: "all query parameters tracked",
			raw:  "https://example.com/x?utm_campaign=c&gclid=g&ref=nav",
			want: "https://example.com/x",
		},
		{
			name:    "unsupported scheme",
			raw:     "mailto:someone@example.com",
			wantErr: errUnsupportedScheme,
		},
		{
			name:    "relative without base",
			raw:     "/only/a/path",
			wantErr: errUnsupportedScheme,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := Canonicalize(test.raw, test.base)
			if test.wantErr != nil {
				if !errors.Is(err, test.wantErr) {
					t.Fatalf("Canonicalize error = %v, want %v", err, test.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Canonicalize: %v", err)
			}
			if got != test.want {
				t.Errorf("Canonicalize() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestCrawl_SameSite_ComparesRegistrableDomains(t *testing.T) {
	tests := []struct {
		name string
		a    string
		b    string
		want bool
	}{
		{
			name: "www and blog of one site",
			a:    "https://www.example.com/a",
			b:    "https://blog.example.com/b",
			want: true,
		},
		{
			name: "two-level public suffix",
			a:    "https://www.example.co.uk/",
			b:    "https://shop.example.co.uk/x",
			want: true,
		},
		{
			name: "neighbouring sites",
			a:    "https://example.com",
			b:    "https://example.org",
			want: false,
		},
		{
			name: "share the public suffix only",
			a:    "https://alpha.co.uk",
			b:    "https://beta.co.uk",
			want: false,
		},
		{
			name: "localhost ignores the port",
			a:    "http://localhost:8080/a",
			b:    "http://localhost:9090/b",
			want: true,
		},
		{
			name: "same ip",
			a:    "http://127.0.0.1:8080/",
			b:    "http://127.0.0.1:9090/",
			want: true,
		},
		{
			name: "different ips",
			a:    "http://127.0.0.1/",
			b:    "http://127.0.0.2/",
			want: false,
		},
		{
			name: "unparsable host",
			a:    "://bad",
			b:    "https://example.com/",
			want: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := SameSite(test.a, test.b); got != test.want {
				t.Errorf("SameSite(%q, %q) = %t, want %t", test.a, test.b, got, test.want)
			}
		})
	}
}
