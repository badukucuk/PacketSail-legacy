package instance

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// Lock holds an open file that Windows does not share with other processes.
type Lock struct {
	file *os.File
}

// Acquire prevents another PacketSail instance from starting under this Windows user account.
func Acquire() (*Lock, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("find user configuration directory: %w", err)
	}
	dir := filepath.Join(configDir, "PacketSail")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("create PacketSail state directory: %w", err)
	}

	path := filepath.Join(dir, "packetsail.lock")
	filename, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, fmt.Errorf("encode PacketSail lock path: %w", err)
	}
	// Open with zero share flags and a non-inheritable handle.
	handle, err := syscall.CreateFile(filename, syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		const sharingViolation = syscall.Errno(32)
		if errors.Is(err, sharingViolation) {
			return nil, fmt.Errorf("another PacketSail instance is already running: %w", err)
		}
		return nil, fmt.Errorf("open PacketSail lock file: %w", err)
	}
	return &Lock{file: os.NewFile(uintptr(handle), path)}, nil
}

// Close releases the lock. The empty file can be used by the next instance.
func (lock *Lock) Close() error {
	return lock.file.Close()
}
