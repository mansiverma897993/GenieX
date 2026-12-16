// Copyright 2024-2026 Qualcomm Technologies, Inc. and/or its subsidiaries.
// SPDX-License-Identifier: BSD-3-Clause

//go:build !windows

package server

import "os"

func forceExit() {
	os.Exit(1)
}
