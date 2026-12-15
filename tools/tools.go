//go:build tools

// Package tools pins development tooling versions in go.mod.
// See https://github.com/golang/go/wiki/Modules#how-can-i-track-tool-dependencies-for-a-module
package tools

import (
	_ "github.com/golangci/golangci-lint/v2/cmd/golangci-lint"
)
