// Package web holds LeakyLedger's HTML templates and static assets, compiled
// into the binary so the lab ships as a single file.
package web

import "embed"

//go:embed templates/*.html
var Templates embed.FS

//go:embed static
var Static embed.FS
