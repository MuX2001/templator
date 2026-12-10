//go:build unix

package generator

import "golang.org/x/sys/unix"

func canCreateSubdirectory(parent string) error {
	return unix.Access(parent, unix.W_OK|unix.X_OK)
}
