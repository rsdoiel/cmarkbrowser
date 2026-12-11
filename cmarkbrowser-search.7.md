%cmarkbrowser-search(7) user manual | version 0.0.9 cec0b22
% R. S. Doiel
% 2026-12-11

# NAME

cmarkbrowser-search — search the page, an index set, all your index sets or a service

# DESCRIPTION

S replaces the footer with a search prompt that names where the query will go.
Tab moves to the next target and Shift+Tab to the previous one, Enter runs the
query on the active target and Esc abandons it. A target that is not available
is skipped. The targets are:

Page
: Finds text in the page being read, which is also what / does. The query stays
  here. Type a Go regular expression (the RE2 syntax of the regexp package): the
  page scrolls to the first match at or below the top of the window, every match
  is marked and the current one is highlighted. n goes to the next match and N to
  the previous one, wrapping at either end. A pattern with no upper-case letter
  ignores case; an upper-case letter makes it case sensitive; write (?i) or
  (?-i) to decide yourself. The lines of one paragraph count as one run of words,
  so a phrase is found even where the screen wrapped it. / then Enter on an empty
  prompt repeats the last search.

Search Index Set
: Searches the index the site you are reading publishes for cmarkfind, here on
  your machine. The query words are not sent. If you hold a copy of that index (a
  downloaded index set, see cmarkbrowser-db(7)) nothing is sent to the site at
  all. Otherwise the index files the search needs are fetched, and which files
  are fetched depends on the words, so the site can infer something about them.
  Downloading the index set keeps it off the wire.

Search All Index Sets
: Searches every index set you hold together, built, downloaded and referenced,
  and the index the site publishes if it has one and you do not already hold it.
  A referenced index set is fetched as Search Index Set does. A search service is
  never part of it.

Service
: Searches the service the page offers (a Link header with rel="search", the
  search entry of /.well-known/cmarkfind.json, or the urlSearch entry of
  /.well-known/bonbon.json). This is the only target that sends the words you
  typed to another program. A service on another origin than the page's is asked
  about first, with a y/n question, and nothing is sent before y; a yes holds for
  that origin until you quit.

The prompt opens on the target you used last. The first time it opens on Search
Index Set if the site publishes an index, else Search All Index Sets, else Page,
and never on Service. Page results are marks in the page. Search Index Set and
Search All Index Sets results are a page made here, like find's (b runs the
query again; it is not kept in the history). Service
results are the service's own page and are in the history.

What a site offers is learned once per site and run, when you first press S or
open the Search menu, and never when a page loads; the prompt says (checking...)
until it knows.

The Search menu (Alt+S, or : then S) holds these searches and the Indexer
submenu. Rows that do not apply are greyed, with the reason beside them.

# SEE ALSO

cmarkbrowser(1), cmarkbrowser-db(7), cmarkbrowser-reading(7)
