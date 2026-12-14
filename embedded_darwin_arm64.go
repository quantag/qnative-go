// SPDX-License-Identifier: LicenseRef-QNative-Evaluation
// Copyright 2026 Quantag IT Solutions GmbH

//go:build darwin && arm64

package qnative

import _ "embed"

//go:embed native/osx-arm64/libqarm.dylib
var embeddedLibrary []byte

const embeddedSystem = "osx-arm64"

const embeddedFile = "libqarm.dylib"
