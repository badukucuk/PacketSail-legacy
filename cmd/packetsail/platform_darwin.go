package main

import "github.com/badukucuk/PacketSail/internal/macosproxy"

const (
	defaultHTTPProxy    = false
	supportsSystemProxy = true
)

func prepareOutput() func() { return func() {} }

func startTray(_ func()) (func(), error) { return func() {}, nil }

func recoverSystemProxy() error { return macosproxy.Recover() }

func configureSystemProxy() (func() error, error) {
	session, err := macosproxy.Start()
	if err != nil {
		return nil, err
	}
	return session.Stop, nil
}
