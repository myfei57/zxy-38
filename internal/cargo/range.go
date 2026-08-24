package cargo

import (
	"fmt"

	"coldchain/internal/ns"
)

// Compatible reports whether a cargo band fits a zone band.
func Compatible(band TempRange, zone ns.Zone) bool {
	return band.Min >= zone.MinTemp && band.Max <= zone.MaxTemp
}

// ValidateBand rejects impossible bands.
func ValidateBand(band TempRange) error {
	if band.Min > band.Max {
		return fmt.Errorf("cargo: band min %v exceeds max %v", band.Min, band.Max)
	}
	return nil
}
