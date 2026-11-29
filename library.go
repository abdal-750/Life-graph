// Package lifegraph embeds the Life Graph SilverBullet library so the lifegraph program is a single file.
package lifegraph

import "embed"

// Library holds library/LifeGraph (plug, pages, templates, skills, starter pages, .stignore).
//
//go:embed all:library/LifeGraph
var Library embed.FS
