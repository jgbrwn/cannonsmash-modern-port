// Package settings loads and saves user preferences as strict, versioned JSON.
//
// Load always returns a usable configuration. If a settings file is absent,
// it returns Default without an error; if a file cannot be decoded or
// validated, it returns Default together with an error. Save validates the
// complete configuration before replacing the destination atomically.
package settings
