package choice

import _ "embed"

// Source is decision.go: the exporter uses the very same handwritten choice
// implementation as runtime.
//
//go:embed decision.go
var Source string
