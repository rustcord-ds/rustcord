package memguard

import "fmt"

type Profile struct {
	Name       string
	MaxRSSMB   int
	MediaCache int
}

func DefaultDesktop() Profile {
	return Profile{
		Name:       "rustcord-0.4.50-lean",
		MaxRSSMB:   100,
		MediaCache: 48,
	}
}

func (p Profile) Check(observedMB int) error {
	if observedMB > p.MaxRSSMB {
		return fmt.Errorf("rss %d MB exceeds RustCord budget (%d MB)", observedMB, p.MaxRSSMB)
	}
	return nil
}
