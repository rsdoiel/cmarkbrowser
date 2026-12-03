//go:build !race

package search

import "time"

// bigPageLimit is how long a very big page may take.
const bigPageLimit = 4 * time.Second
