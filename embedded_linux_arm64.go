// SPDX-License-Identifier: LicenseRef-QNative-Evaluation
// Copyright 2026 Quantag IT Solutions GmbH

//go:build linux && arm64

package qnative

import _ "embed"

//go:embed native/linux-arm64/libqarm.so
var embeddedLibrary []byte

const embeddedSystem = "linux-arm64"

const embeddedFile = "libqarm.so"
