//go:build tools

// Package tools keeps in go.mod what gomobile binds, and what it needs of its own
// module to do it, which nothing else here imports.
package tools

import (
	_ "github.com/ivanizag/izlisa/frontend/shared/bridge"
	_ "golang.org/x/mobile/bind"
)
