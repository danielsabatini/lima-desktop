package lima

import (
	"context"
	"encoding/json"
	"errors"
)

// maxInfoBytes limits the output of "limactl info".
const maxInfoBytes = 1 << 20

// Info describes the installed Lima. Only these fields are decoded: the output
// of limactl also holds paths of credentials, which never enter the application.
type Info struct {
	Version  string   `json:"version"`
	LimaHome string   `json:"limaHome"`
	VMTypes  []string `json:"vmTypes"`
	HostOS   string   `json:"hostOS"`
	HostArch string   `json:"hostArch"`
}

// Info runs "limactl info".
func (c Client) Info(ctx context.Context) (Info, error) {
	const what = "get Lima information"
	output, err := c.query(ctx, what, maxInfoBytes, "info")
	if err != nil {
		return Info{}, err
	}

	var info Info
	if err := json.Unmarshal(output, &info); err != nil {
		return Info{}, unreadableOutput(what, err)
	}
	if info.Version == "" || info.LimaHome == "" {
		return Info{}, unreadableOutput(what, errors.New("version or limaHome is missing"))
	}
	return info, nil
}
