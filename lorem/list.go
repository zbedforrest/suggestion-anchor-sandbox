package lorem

import "net/url"

// nextIpsum returns the page after cursor, encoded for a URL.
func nextIpsum(base, cursor string) string {
	if cursor == "" {
		return base
	}
	kind := cursor[0]
	return base + "?kind=" + string(kind) + "&cursor=" + url.QueryEscape(cursor)
}
