// Copyright 2024-2026 Qualcomm Technologies, Inc. and/or its subsidiaries.
// SPDX-License-Identifier: BSD-3-Clause

package server

import (
	"os"

	"golang.org/x/sys/windows"
)

func forceExit() {
	_ = windows.TerminateProcess(windows.CurrentProcess(), 1)
	os.Exit(1)
}
