package update

import "testing"

func TestOutdated(t *testing.T) {
	tests := []struct {
		name    string
		current string
		latest  string
		want    bool
		wantErr bool
	}{
		{name: "newer patch", current: "v1.2.3", latest: "v1.2.4", want: true},
		{name: "newer minor beats patch", current: "v1.2.9", latest: "v1.3.0", want: true},
		{name: "numeric not lexical", current: "v1.9.0", latest: "v1.10.0", want: true},
		{name: "newer major", current: "v1.9.9", latest: "v2.0.0", want: true},
		{name: "same", current: "v1.2.3", latest: "v1.2.3"},
		{name: "older latest", current: "v1.3.0", latest: "v1.2.9"},
		{name: "v prefix is optional", current: "1.2.3", latest: "v1.2.4", want: true},
		{name: "dev is never outdated", current: "dev", latest: "v9.9.9"},
		{name: "pre-release before its release", current: "v1.0.0-rc.1", latest: "v1.0.0", want: true},
		{name: "release after pre-release", current: "v1.0.0", latest: "v1.0.1-rc.1", want: true},
		{name: "release not older than own pre-release", current: "v1.0.0", latest: "v1.0.0-rc.1"},
		{name: "numeric identifiers compare as numbers", current: "v1.0.0-rc.2", latest: "v1.0.0-rc.10", want: true},
		{name: "text identifiers compare as text", current: "v1.0.0-alpha", latest: "v1.0.0-beta", want: true},
		{name: "numbers before text", current: "v1.0.0-1", latest: "v1.0.0-alpha", want: true},
		{name: "more identifiers is later", current: "v1.0.0-alpha", latest: "v1.0.0-alpha.1", want: true},
		{name: "build metadata ignored", current: "v1.0.0+a", latest: "v1.0.0+b"},
		{name: "invalid latest", current: "v1.0.0", latest: "latest", wantErr: true},
		{name: "invalid current", current: "1.0", latest: "v1.0.0", wantErr: true},
		{name: "negative number", current: "v1.-1.0", latest: "v1.0.0", wantErr: true},
		{name: "empty latest", current: "v1.0.0", latest: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Outdated(tt.current, tt.latest)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Outdated(%q, %q) error = %v; wantErr %v", tt.current, tt.latest, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Outdated(%q, %q) = %v; want %v", tt.current, tt.latest, got, tt.want)
			}
		})
	}
}
