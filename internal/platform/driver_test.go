package platform

import "testing"

func TestQEMUBinary(t *testing.T) {
	tests := []struct {
		name   string
		goarch string
		env    map[string]string
		want   string
		wantOK bool
	}{
		{name: "amd64", goarch: "amd64", want: "qemu-system-x86_64", wantOK: true},
		{name: "arm64", goarch: "arm64", want: "qemu-system-aarch64", wantOK: true},
		{name: "arm", goarch: "arm", want: "qemu-system-arm", wantOK: true},
		{name: "ppc64le", goarch: "ppc64le", want: "qemu-system-ppc64", wantOK: true},
		{name: "riscv64", goarch: "riscv64", want: "qemu-system-riscv64", wantOK: true},
		{name: "s390x", goarch: "s390x", want: "qemu-system-s390x", wantOK: true},
		{name: "unsupported architecture", goarch: "mips"},
		{
			name:   "environment variable overrides the binary",
			goarch: "amd64",
			env:    map[string]string{"QEMU_SYSTEM_X86_64": "/opt/qemu/bin/qemu-system-x86_64"},
			want:   "/opt/qemu/bin/qemu-system-x86_64",
			wantOK: true,
		},
		{
			name:   "only the first token of the variable is the binary",
			goarch: "amd64",
			env:    map[string]string{"QEMU_SYSTEM_X86_64": "qemu-custom -cpu Haswell-v4"},
			want:   "qemu-custom",
			wantOK: true,
		},
		{
			name:   "blank variable is ignored",
			goarch: "amd64",
			env:    map[string]string{"QEMU_SYSTEM_X86_64": "   "},
			want:   "qemu-system-x86_64",
			wantOK: true,
		},
		{
			name:   "variable of another architecture is ignored",
			goarch: "amd64",
			env:    map[string]string{"QEMU_SYSTEM_AARCH64": "other"},
			want:   "qemu-system-x86_64",
			wantOK: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			getenv := func(key string) string { return tt.env[key] }

			got, ok := QEMUBinary(tt.goarch, getenv)

			if got != tt.want || ok != tt.wantOK {
				t.Errorf("QEMUBinary() = (%q, %t), want (%q, %t)", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}
