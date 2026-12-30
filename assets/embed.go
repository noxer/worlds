// Package assets embeds all game content: Kenney art, Tiled maps and
// tilesets, and dialog files. Embedding keeps desktop and browser builds
// identical and self-contained.
package assets

import "embed"

//go:embed world.yaml combat.yaml items.yaml quests.yaml shops.yaml wild.yaml villages.yaml roads.yaml debug.yaml tiles tilesets maps dialog
var FS embed.FS
