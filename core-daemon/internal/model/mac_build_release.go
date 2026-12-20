//go:build darwin && mac_release

package model

const (
	macBuild       = MacRelease
	MacProductName = "Barium"
	// Stable on-disk identity, also bound to encrypted state and managed blocks.
	MacDataName      = "Boreal"
	MacSupportFolder = ".boreal"
	MacSyncPrefix    = "boreal-sync-"
	macDefaultPort   = 17891
	macSyncFile      = "boreal-sync-v1.json"
)

// Capability describes the compiled driver. Actual authorization is checked
// on every activation and cannot be supplied by a settings document.
func macDrivers() MacDrivers { return MacDrivers{SystemProxy: true, TUN: true} }
