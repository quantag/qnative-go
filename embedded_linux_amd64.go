// SPDX-License-Identifier: LicenseRef-QNative-Evaluation
// Copyright 2026 Quantag IT Solutions GmbH

//go:build linux && amd64

package qnative

import _ "embed"

//go:embed native/linux-x64/libqarm.so
var embeddedLibrary []byte

const embeddedSystem = "linux-x64"

const embeddedFile = "libqarm.so"
