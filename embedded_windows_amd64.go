// SPDX-License-Identifier: LicenseRef-QNative-Evaluation
// Copyright 2026 Quantag IT Solutions GmbH

//go:build windows && amd64

package qnative

import _ "embed"

//go:embed native/win-x64/qarm.dll
var embeddedLibrary []byte

const embeddedSystem = "win-x64"

const embeddedFile = "qarm.dll"
