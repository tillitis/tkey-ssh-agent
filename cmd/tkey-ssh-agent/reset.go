// SPDX-FileCopyrightText: 2026 Tillitis AB <tillitis.se>
// SPDX-License-Identifier: BSD-2-Clause

package main

import (
	"fmt"
	"time"

	"github.com/tillitis/tkeyclient"
)

// appCmd implements tkeyclient.Cmd for the standardized reset
// command, so it can be sent with tkeyclient.NewFrameBuf without
// needing a fork of tkeysign.
type appCmd struct {
	code   byte
	name   string
	cmdLen tkeyclient.CmdLen
}

func (c appCmd) Code() byte {
	return c.code
}

func (c appCmd) CmdLen() tkeyclient.CmdLen {
	return c.cmdLen
}

func (c appCmd) Endpoint() tkeyclient.Endpoint {
	return tkeyclient.DestApp
}

func (c appCmd) String() string {
	return c.name
}

// cmdReset is the standardized reset command that well-behaved TKey
// device apps (e.g. tkey-fido2, tkey-boot-verifier's verifier, and
// the Castor build of tkey-device-signer) implement on top of the
// TKey Framing Protocol, so a client can ask whatever app is
// currently running to reset the TKey via the sys_reset() syscall.
var cmdReset = appCmd{0xfe, "cmdReset", tkeyclient.CmdLen4}

// ResetType selects which state the TKey firmware should start in
// after a reset. See the TKey firmware's reset syscall for the full
// set of values.
type ResetType uint8

// ResetTypeStartClient asks firmware to wait for a device app to be
// loaded from the client (host) over the wire, the same state
// firmware is in right after a cold boot with an empty flash.
const ResetTypeStartClient ResetType = 5

// ResetTypeStartDefault asks firmware to boot the same way it would
// on a cold boot: the app in flash slot 0 (typically a verified boot
// loader), letting whatever is normally installed on the TKey take
// over again.
const ResetTypeStartDefault ResetType = 0

// sendReset asks whatever app is currently running on tk (not
// necessarily tkey-ssh-agent's signer) to reset the TKey using the
// standardized reset command, to reclaim it from another resident
// app such as tkey-fido2 so the signer app can be loaded fresh over
// the wire. It only works against apps that implement this command;
// against an app that doesn't, the write is silently ignored by the
// device and the caller will see no state change after reconnecting.
//
// No response is sent for this command: on success the device resets
// immediately, so tk is no longer usable afterwards. The caller must
// close tk and reconnect.
func sendReset(tk *tkeyclient.TillitisKey, resetType ResetType) error {
	id := 1
	tx, err := tkeyclient.NewFrameBuf(cmdReset, id)
	if err != nil {
		return fmt.Errorf("NewFrameBuf: %w", err)
	}

	tx[2] = byte(resetType)
	tx[3] = 0 // next-app-data byte; unused when resetting straight to client mode

	tkeyclient.Dump("sendReset tx", tx)
	if err = tk.Write(tx); err != nil {
		return fmt.Errorf("Write: %w", err)
	}

	// tkeyclient doesn't expose the underlying serial port's Drain(),
	// and its Close() doesn't wait for pending output to actually be
	// transmitted before tearing down the connection. Give the OS a
	// moment to flush these bytes out over USB before the caller
	// closes and reconnects; otherwise the reset can be silently
	// dropped and the device never resets at all, which was observed
	// intermittently on real hardware.
	time.Sleep(250 * time.Millisecond)

	return nil
}

// resetTKey connects to the TKey and, if a device app is currently
// running, asks it to reset the TKey into its default boot path
// (flash slot 0, typically a verified boot loader), handing control
// back to whatever is normally installed. This only works against
// apps that implement the standardized reset command; if the TKey is
// already sitting in firmware mode waiting for a client to load an
// app, there is nothing running to ask, and this is an error.
func resetTKey(devPath string, speed int) error {
	tkeyclient.SilenceLogging()

	if devPath == "" {
		var err error
		devPath, err = tkeyclient.DetectSerialPort(false)
		if err != nil {
			return fmt.Errorf("DetectSerialPort: %w", err)
		}
	}

	tk := tkeyclient.New()

	options := []func(*tkeyclient.TillitisKey){}
	if speed != 0 {
		options = append(options, tkeyclient.WithSpeed(speed))
	}

	if err := tk.Connect(devPath, options...); err != nil {
		return fmt.Errorf("could not open %s: %w", devPath, err)
	}
	defer tk.Close()

	nameVer, err := tk.GetNameVersion()
	if err == nil && nameVer.Name0 == wantFWName0 && nameVer.Name1 == wantFWName1 {
		return fmt.Errorf("TKey is waiting for an app to be loaded; nothing running to reset")
	}

	if err := sendReset(tk, ResetTypeStartDefault); err != nil {
		return fmt.Errorf("couldn't reset TKey: %w", err)
	}

	return nil
}
