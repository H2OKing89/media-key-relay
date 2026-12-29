//go:build windows

package main

import (
	"errors"
	"os"
	"syscall"
	"unsafe"
)

const configSupported = true

// Go reports made-up permission bits on Windows, so openProblem ignores them.
const modeBitsArePermissions = false

var (
	advapi32        = syscall.NewLazyDLL("advapi32.dll")
	getSecurityInfo = advapi32.NewProc("GetSecurityInfo")
	getACE          = advapi32.NewProc("GetAce")
)

const (
	readControl         = 0x00020000
	seFileObject        = 1
	ownerAndDACL        = 0x1 | 0x4
	accessAllowedACE    = 0
	accessDeniedACE     = 1
	inheritOnlyACE      = 0x08
	sidLocalSystem      = "S-1-5-18"
	sidAdministrators   = "S-1-5-32-544"
	sidOwnerRightsAlias = "S-1-3-4"
)

type aclHeader struct {
	revision, sbz1 byte
	size, count    uint16
	sbz2           uint16
}

type accessACE struct {
	kind, flags byte
	size        uint16
	mask        uint32
	sidStart    uint32
}

// openConfig opens the file once, without following a link, and checks the
// opened handle: a regular file that only the current user, SYSTEM and
// Administrators have any access to. It is the counterpart of mode 0600.
func openConfig(path string) (*os.File, error) {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	share := uint32(syscall.FILE_SHARE_READ | syscall.FILE_SHARE_WRITE | syscall.FILE_SHARE_DELETE)
	handle, err := syscall.CreateFile(name, syscall.GENERIC_READ|readControl, share, nil,
		syscall.OPEN_EXISTING, syscall.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, err
	}
	if err := checkConfigHandle(handle); err != nil {
		_ = syscall.CloseHandle(handle)
		return nil, err
	}
	return os.NewFile(uintptr(handle), path), nil
}

func checkConfigHandle(handle syscall.Handle) error {
	kind, err := syscall.GetFileType(handle)
	if err != nil || kind != syscall.FILE_TYPE_DISK {
		return errors.New("configuration must be a regular file")
	}
	var info syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(handle, &info); err != nil {
		return err
	}
	if info.FileAttributes&(syscall.FILE_ATTRIBUTE_DIRECTORY|syscall.FILE_ATTRIBUTE_REPARSE_POINT) != 0 {
		return errors.New("configuration must be a regular file")
	}
	return checkPrivate(handle)
}

// checkPrivate fails closed: anything it cannot read or does not understand
// counts as not private.
func checkPrivate(handle syscall.Handle) error {
	user, err := currentUserSID()
	if err != nil {
		return err
	}
	trusted := func(sid *syscall.SID) bool {
		s, err := sid.String()
		return err == nil && (s == user || s == sidLocalSystem || s == sidAdministrators)
	}

	var owner *syscall.SID
	var dacl *aclHeader
	var descriptor uintptr
	status, _, _ := getSecurityInfo.Call(uintptr(handle), seFileObject, ownerAndDACL,
		uintptr(unsafe.Pointer(&owner)), 0, uintptr(unsafe.Pointer(&dacl)), 0,
		uintptr(unsafe.Pointer(&descriptor)))
	if status != 0 {
		return errNotPrivate
	}
	// owner and dacl point into descriptor, so it is freed last.
	defer func() { _, _ = syscall.LocalFree(syscall.Handle(descriptor)) }()

	// A missing DACL grants everyone full access.
	if owner == nil || dacl == nil || !trusted(owner) {
		return errNotPrivate
	}
	for i := range int(dacl.count) {
		var ace *accessACE
		ok, _, _ := getACE.Call(uintptr(unsafe.Pointer(dacl)), uintptr(i), uintptr(unsafe.Pointer(&ace)))
		if ok == 0 {
			return errNotPrivate
		}
		if ace.flags&inheritOnlyACE != 0 || ace.kind == accessDeniedACE {
			continue
		}
		if ace.kind != accessAllowedACE {
			return errNotPrivate
		}
		sid := (*syscall.SID)(unsafe.Pointer(&ace.sidStart))
		if s, err := sid.String(); err == nil && s == sidOwnerRightsAlias {
			continue // applies to the owner, checked above
		}
		if !trusted(sid) {
			return errNotPrivate
		}
	}
	return nil
}

func currentUserSID() (string, error) {
	token, err := syscall.OpenCurrentProcessToken()
	if err != nil {
		return "", err
	}
	defer func() { _ = token.Close() }()
	user, err := token.GetTokenUser()
	if err != nil {
		return "", err
	}
	return user.User.Sid.String()
}
