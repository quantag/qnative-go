// SPDX-License-Identifier: LicenseRef-QNative-Evaluation
// Copyright 2026 Quantag IT Solutions GmbH

//go:build darwin && amd64

package qnative

import _ "embed"

//go:embed native/osx-x64/libqarm.dylib
var embeddedLibrary []byte

const embeddedSystem = "osx-x64"

const embeddedFile = "libqarm.dylib"
