package ui

import (
	"net/url"
	"strings"

	"github.com/rsdoiel/markdownweb/opensearch"
	"github.com/rsdoiel/markdownweb/page"
)

// offersService reports whether a page at addr can offer a search service: a
// web page only, never a local file, a corpus page or a bookmark page
// (cmarkbrowser DR-0005 item 1).
func offersService(addr string) bool {
	u, err := url.Parse(addr)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// servicesOf returns the search services the response that served p offered in
// its Link headers, with no request. A service on another origin is kept and
// marked, so the hint can name its host and S can ask before a query goes there
// (DR-0005 item 5).
func servicesOf(p *page.Page) []opensearch.Service {
	if p == nil || !offersService(p.URL) {
		return nil
	}
	u, err := url.Parse(p.URL)
	if err != nil {
		return nil
	}
	return opensearch.FromLinks(p.Links, opensearch.Policy{Origin: u.Scheme + "://" + u.Host, AnyOrigin: true})
}

// searchHint is what the footer's S key says when the page offers a service:
// "search TITLE", the title being the link's, else the service's host; a
// service on another origin also names its host. "" when there is none.
func (m Model) searchHint() string {
	if len(m.services) == 0 {
		return ""
	}
	s := m.services[0]
	host := ""
	if u, err := url.Parse(s.Description); err == nil {
		host = u.Host
	}
	name := strings.TrimSpace(s.Title)
	if name == "" {
		name = host
	} else if s.CrossOrigin {
		name += " (" + host + ")"
	}
	return "search " + name
}
