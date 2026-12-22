// SPDX-FileCopyrightText: 2026 Tillitis AB <tillitis.se>
// SPDX-License-Identifier: BSD-2-Clause

//go:build unix

package main

import (
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestIsStaleSocket(t *testing.T) {
	t.Parallel()

	t.Run("socket nobody listens on", func(t *testing.T) {
		t.Parallel()

		path := filepath.Join(t.TempDir(), "agent.sock")
		l, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
		if err != nil {
			t.Fatal(err)
		}
		// Leave the socket file behind, as a killed agent does.
		l.SetUnlinkOnClose(false)
		if err = l.Close(); err != nil {
			t.Fatal(err)
		}

		if !isStaleSocket(path) {
			t.Error("a socket nobody listens on should be stale")
		}
	})

	t.Run("socket of a running agent", func(t *testing.T) {
		t.Parallel()

		path := filepath.Join(t.TempDir(), "agent.sock")
		l, err := net.Listen("unix", path)
		if err != nil {
			t.Fatal(err)
		}
		defer l.Close()

		if isStaleSocket(path) {
			t.Error("a socket with a listener should not be stale")
		}
	})

	t.Run("regular file", func(t *testing.T) {
		t.Parallel()

		path := filepath.Join(t.TempDir(), "agent.sock")
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}

		if isStaleSocket(path) {
			t.Error("a regular file should not be treated as a stale socket")
		}
	})

	t.Run("missing path", func(t *testing.T) {
		t.Parallel()

		if isStaleSocket(filepath.Join(t.TempDir(), "agent.sock")) {
			t.Error("a missing path should not be stale")
		}
	})
}
