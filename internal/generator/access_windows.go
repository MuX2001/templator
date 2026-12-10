package generator

import "golang.org/x/sys/windows"

func canCreateSubdirectory(parent string) error {
	name, err := windows.UTF16PtrFromString(parent)
	if err != nil {
		return err
	}
	// FILE_APPEND_DATA on a directory requests the FILE_ADD_SUBDIRECTORY
	// access right. Opening the existing directory checks the caller's ACL.
	h, err := windows.CreateFile(name, windows.FILE_APPEND_DATA,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return err
	}
	return windows.CloseHandle(h)
}
