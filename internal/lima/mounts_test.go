package lima

import (
	"reflect"
	"testing"
)

func TestClientListSharedFolders(t *testing.T) {
	entry := func(config string) []byte {
		return []byte(`{"name":"dev","status":"Stopped","config":` + config + `}` + "\n")
	}
	for name, test := range map[string]struct {
		config string
		known  bool
		want   []Mount
	}{
		"none": {`{"os":"Linux"}`, true, nil},
		"read and write": {
			`{"os":"Linux","mounts":[{"location":"/home/ana"},{"location":"/tmp/lima","writable":true}]}`,
			true, []Mount{{Location: "~"}, {Location: "/tmp/lima", Writable: true}},
		},
		// Without a configuration nothing can be said about the folders.
		"unknown": {`{}`, false, nil},
	} {
		t.Run(name, func(t *testing.T) {
			instances, err := listWith(t, entry(test.config))
			if err != nil {
				t.Fatal(err)
			}
			got := instances[0]
			if got.MountsKnown != test.known || !reflect.DeepEqual(got.Mounts, test.want) {
				t.Errorf("mounts = %t %+v, want %t %+v", got.MountsKnown, got.Mounts, test.known, test.want)
			}
		})
	}
}
