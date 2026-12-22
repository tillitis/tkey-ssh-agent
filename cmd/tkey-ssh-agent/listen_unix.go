// SPDX-FileCopyrightText: 2023 Tillitis AB <tillitis.se>
// SPDX-License-Identifier: BSD-2-Clause

//go:build unix

package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"syscall"
	"time"
)

func nativeListen(path string) (net.Listener, error) {
	syscall.Umask(0o077)

	l, err := net.Listen("unix", path)
	if err != nil {
		return nil, fmt.Errorf("listen: %w", err)
	}
	return l, nil
}

// isStaleSocket reports whether path is a Unix socket that nothing
// listens on, like the one an agent leaves behind when it is killed
// or crashes. A socket that accepts a connection belongs to a running
// agent, and anything that is not a socket is not ours to judge.
func isStaleSocket(path string) bool {
	fi, err := os.Lstat(path)
	if err != nil || fi.Mode()&os.ModeSocket == 0 {
		return false
	}

	conn, err := net.DialTimeout("unix", path, time.Second)
	if err == nil {
		_ = conn.Close()
		return false
	}

	return errors.Is(err, syscall.ECONNREFUSED)
}
