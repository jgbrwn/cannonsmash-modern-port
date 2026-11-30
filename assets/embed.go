// Package assets exposes the self-contained runtime asset bundle.
package assets

import "embed"

// Files contains every runtime asset. Original assets retain their upstream
// paths beneath Parts and wav so loaders can share filesystem-based tests.
//
//go:embed fonts shaders wav audio Parts branding/icon-16.png branding/icon-32.png branding/icon-48.png branding/icon-256.png
var Files embed.FS

func Read(name string) ([]byte, error) { return Files.ReadFile(name) }
