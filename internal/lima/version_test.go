package lima

import (
	"errors"
	"testing"
)

func TestAtLeast(t *testing.T) {
	tests := []struct {
		name    string
		version string
		minimum string
		want    bool
		wantErr error
	}{
		{name: "equal", version: "v2.0.0", minimum: MinimumVersion, want: true},
		{name: "newer", version: "v2.3.0", minimum: MinimumVersion, want: true},
		{name: "older", version: "v1.2.3", minimum: MinimumVersion},
		{name: "without v prefix", version: "2.1.0", minimum: "v2.0.0", want: true},
		{name: "pre-release of the minimum is older", version: "v2.0.0-rc.1", minimum: MinimumVersion},
		{name: "pre-release of a newer version", version: "v2.3.0-rc.0", minimum: MinimumVersion, want: true},
		{name: "development build", version: "v2.3.0-12-gabc1234", minimum: MinimumVersion, want: true},
		{name: "development build of the minimum", version: "v2.0.0-3-gabc1234", minimum: MinimumVersion},
		{name: "compares numbers, not text", version: "v2.10.0", minimum: "2.9.0", want: true},
		{name: "unrecognized version", version: "<unknown>", minimum: MinimumVersion, wantErr: ErrUnrecognizedVersion},
		{name: "empty version", version: "", minimum: MinimumVersion, wantErr: ErrUnrecognizedVersion},
		{name: "unrecognized minimum", version: "v2.3.0", minimum: "latest", wantErr: ErrUnrecognizedVersion},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := AtLeast(tt.version, tt.minimum)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("AtLeast() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("AtLeast(%q, %q) = %t, want %t", tt.version, tt.minimum, got, tt.want)
			}
		})
	}
}
