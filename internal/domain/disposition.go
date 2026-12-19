package domain

// Disposition is the enforcement disposition of a normalized event
// (DOM-2 vocabulary; port of the Disposition enum). The zero value represents
// a null/absent disposition.
type Disposition string

const (
	DispositionAllowed    Disposition = "ALLOWED"
	DispositionDetected   Disposition = "DETECTED"
	DispositionPrevented  Disposition = "PREVENTED"
	DispositionUnresolved Disposition = "UNRESOLVED"
	DispositionIncident   Disposition = "INCIDENT"
)

// Valid reports whether d is one of the known dispositions.
func (d Disposition) Valid() bool {
	switch d {
	case DispositionAllowed, DispositionDetected, DispositionPrevented,
		DispositionUnresolved, DispositionIncident:
		return true
	default:
		return false
	}
}
