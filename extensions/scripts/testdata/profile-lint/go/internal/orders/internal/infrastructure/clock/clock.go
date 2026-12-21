// Package clock is an infrastructure package that imports nothing of the component. The check
// imports it from application/ to prove the layer rule: an import of the package beside it would
// be an import cycle, which the compiler rejects before the linter runs.
package clock

import "time"

// Now returns the current time.
func Now() time.Time {
	return time.Now()
}
