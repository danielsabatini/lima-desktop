package platform

// EnsurePrivateDir creates path if it does not exist and rejects symbolic links
// and files.
//
// POSIX permissions do not apply to Windows: the directories used by the
// application live in the user profile, whose default access control lists
// already restrict them to that user. The application does not change them.
func EnsurePrivateDir(path string) error {
	_, err := makeDir(path)
	return err
}
