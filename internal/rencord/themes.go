package rencord

type ThemePreset struct {
	ID          string
	AccentHex   string
	CompactMode bool
}

var BuiltinPresets = []ThemePreset{
	{ID: "ferris-dark", AccentHex: "#f97316", CompactMode: false},
	{ID: "obsidian-compact", AccentHex: "#6366f1", CompactMode: true},
	{ID: "midnight-slate", AccentHex: "#38bdf8", CompactMode: false},
}

func Lookup(id string) (ThemePreset, bool) {
	for _, preset := range BuiltinPresets {
		if preset.ID == id {
			return preset, true
		}
	}
	return ThemePreset{}, false
}
