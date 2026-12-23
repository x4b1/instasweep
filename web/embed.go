// Package web holds the built frontend. Build it with `npm run build` in this folder.
package web

import "embed"

// Dist is the built frontend, under dist/.
//
//go:embed all:dist
var Dist embed.FS
