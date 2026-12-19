package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/rustcord-tools/rustcord-ctl/internal/memguard"
	"github.com/rustcord-tools/rustcord-ctl/internal/rencord"
)

func main() {
	peakMB := flag.Int("rss", 92, "Observed resident memory in MB")
	themeID := flag.String("theme", "ferris-dark", "Rencord theme preset ID")
	flag.Parse()

	profile := memguard.DefaultDesktop()
	if err := profile.Check(*peakMB); err != nil {
		fmt.Fprintln(os.Stderr, "WARN:", err)
		os.Exit(1)
	}

	theme, ok := rencord.Lookup(*themeID)
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown theme preset: %s\n", *themeID)
		os.Exit(2)
	}

	fmt.Printf("RustCord v0.4.50 | profile=%s | rss=%d/%dMB | theme=%s (%s)\n",
		profile.Name, *peakMB, profile.MaxRSSMB, theme.ID, theme.AccentHex)
}
