//go:build race

package search

import "time"

// bigPageLimit is how long a very big page may take; the race detector makes
// the work many times slower.
const bigPageLimit = 20 * time.Second
