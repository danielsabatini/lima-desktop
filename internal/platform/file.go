package platform

import (
	"errors"
	"os"
)

const unreadableFile = "The file cannot be read."

// InspectFile checks that the path points to a readable, nonempty regular file
// and reports its size. It follows symbolic links and can block.
func InspectFile(path string) (size int64, problem string) {
	info, err := os.Stat(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return 0, "The file does not exist."
	case err != nil:
		return 0, unreadableFile
	case !info.Mode().IsRegular():
		return 0, "Choose a file, not a folder."
	case info.Size() == 0:
		return 0, "The file is empty."
	}
	//nolint:gosec // G304: The user selects this regular file. Opening checks readability; no bytes are read.
	file, err := os.Open(path)
	if err != nil {
		return 0, unreadableFile
	}
	if err := file.Close(); err != nil {
		return 0, unreadableFile
	}
	return info.Size(), ""
}
