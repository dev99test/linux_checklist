package platform

import (
	"fmt"
	"os"
	"os/user"
	"strconv"
	"syscall"
)

func FileMode(path string) (os.FileMode, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	return info.Mode().Perm(), nil
}

func FileOwner(path string) (uid, gid int, err error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, 0, err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, 0, fmt.Errorf("stat type assertion failed")
	}
	return int(stat.Uid), int(stat.Gid), nil
}

func LookupUser(name string) (int, error) {
	usr, err := user.Lookup(name)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(usr.Uid)
}

func LookupGroup(name string) (int, error) {
	grp, err := user.LookupGroup(name)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(grp.Gid)
}

func IsRoot() bool {
	return os.Geteuid() == 0
}
