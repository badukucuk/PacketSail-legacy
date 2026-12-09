package main

import (
	"errors"
	"flag"
	"log"
	"os"
	"path/filepath"
)

const (
	defaultHTTPProxy    = true
	supportsSystemProxy = false
)

var errSystemProxyUnsupported = errors.New("system proxy management is available on macOS only")

func recoverSystemProxy() error { return errSystemProxyUnsupported }

func configureSystemProxy() (func() error, error) { return nil, errSystemProxyUnsupported }

func prepareOutput() func() {
	// GUI launches have no standard handles unless the caller redirects them.
	_, stdoutErr := os.Stdout.Stat()
	_, stderrErr := os.Stderr.Stat()
	if stdoutErr == nil && stderrErr == nil {
		return func() {}
	}

	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return func() {}
	}
	logDir := filepath.Join(cacheDir, "PacketSail")
	if err := os.MkdirAll(logDir, 0700); err != nil {
		return func() {}
	}
	file, err := os.OpenFile(filepath.Join(logDir, "packetsail.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return func() {}
	}
	if stdoutErr != nil {
		os.Stdout = file
	}
	if stderrErr != nil {
		os.Stderr = file
		flag.CommandLine.SetOutput(file)
		log.SetOutput(file)
	}
	return func() { _ = file.Close() }
}
