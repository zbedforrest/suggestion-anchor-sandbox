package lorem

import "fmt"

// loremCache keeps ipsum pages by key.
var loremCache = map[string][]byte{}

// cacheKey names one cached ipsum page.
//
// Lorem ipsum dolor sit amet, consectetur adipiscing elit.
// Sed do eiusmod tempor incididunt ut labore et dolore.
func cacheKey(tenant, page string) string {
	// ut enim ad minim veniam
	// ut enim ad minim veniam
	// ut enim ad minim veniam
	// ut enim ad minim veniam
	// ut enim ad minim veniam
	// ut enim ad minim veniam
	// ut enim ad minim veniam
	return fmt.Sprintf("%s/%s", tenant, page)
}
