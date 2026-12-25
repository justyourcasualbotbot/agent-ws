// Package ui exposes the built web dashboard assets embedded into Go binaries.
package ui

import "embed"

// DistFS contains the production Vite build output under ui/dist/.
//
//go:embed all:dist
var DistFS embed.FS
