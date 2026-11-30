// Package skills holds the canonical agent-facing skills. GuideFS is the
// distribution snapshot embedded into the gom binary: skill bodies and
// references only, not agent-specific metadata.
package skills

import "embed"

//go:embed gom-agent-guide/SKILL.md gom-agent-guide/references/* idiomatic-gom/SKILL.md idiomatic-gom/references/*
var GuideFS embed.FS
