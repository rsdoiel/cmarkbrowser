%cmarkbrowser-db(7) user manual | version 0.0.9 ed81509
% R. S. Doiel
% 2026-12-11

# NAME

cmarkbrowser-db — your index sets and the index file: build, download, refresh

# SYNOPSIS

cmarkbrowser find QUERY

# DESCRIPTION

Your index sets are the indexes cmarkfind keeps on your machine, recorded in one
SQLite file, the index file, and searched offline. There are three kinds. A built
index set is made by fetching a site's pages and indexing them here (F). A
downloaded one is a copy of an index a site publishes, kept whole; searching it
sends the site nothing. A referenced one keeps only the manifest of a published
index, and each search fetches index files from the site, which can show what you
search for. The Search menu's Indexer submenu shows the Index Sets page, one row
per index set with its kind, generation, pages and when it was last checked.

S then Tab to Search All Index Sets searches them together (see
cmarkbrowser-search(7)). Results are a page like any other, with numbered links,
the matching text and a count of the pages searched; b comes back to it and runs
the query again. The query is words, "phrases", AND, OR, NOT and word*; anything
else is searched as plain words.

When the index set a result comes from has facets (the cmarkfind program defines
them with indexer fields), the results page lists them first, under Facets: each
facet's label, and under it its values with how many of the result's pages have
each, such as go (23). The hits follow under Results, numbered as before. A
facet's value is a link, and the links take the first numbers. Following one runs
the same query narrowed to that value, a results page with facets of its own, so
you can narrow again; b comes back to the page you left and runs its query
again. An index set with no facets shows only the hits. find prints the same
page.

F builds the index set of the site being read from every page of the table of
contents that lists the page (a local site is built whole). It reads the whole
site each time, so a big site takes a while; the index set already there is kept
if the build fails. Nothing is added unless F is pressed. To keep a site up to
date from the command line, use the cmarkfind program.

The Indexer submenu keeps your index sets up to date. Download Index Set… asks
first, with the size: download about N files, at least X, from HOST? (the count is
exact and the size a lower bound, since the page text files' sizes are not
listed). y downloads it; n or Esc fetches nothing. Reference Index Set… asks too,
and says that each search will fetch files. Delete Index Set… deletes a
downloaded or referenced index set after asking; it will not delete one you
built. Replace Index Set… makes the site's downloaded or referenced index set
again from the manifest it recorded; the copy you hold stays until the new one is
whole, and files it already has are not fetched again.

A published index is read from a site no faster than one file a second, longer
if the site's robots.txt asks for a Crawl-delay, so a first search of a site's
index or a download can take minutes. A site that answers 429 or 503 ends that
search or change; the next one asks again. A download that does not finish keeps
the files that arrived whole, and the next one fetches the rest.

The status line counts the files and bytes of a download, and the pages of a
build from the web; a search and a build of a local site show no count. Esc
cancels a download or a build (see cmarkbrowser-reading(7) for what it undoes
first). A cancelled download keeps the files it fetched, and the index sets you
hold are unchanged.

Refresh Index Set checks the manifest first. An equal generation says it is
current and fetches no file; a newer one asks the download question; an older
one is refused as a rollback. A referenced index set only has its manifest
replaced. Refresh All Index Sets checks every downloaded and referenced index
set, asks once for all the newer ones, refreshes each, and ends with counts
(refreshed 2, current 1, failed 1) and the first failure's reason. Built index
sets are left alone; the cmarkfind program refreshes those. A failed download or
refresh leaves your index sets as they were.

These write to the index file you share with the cmarkfind program and with
cmarkfind server. If another program has it locked the status line says the index
sets are busy; try again, and nothing is half done.

find QUERY does the search with no browser: it prints the results page's
Markdown on standard output. Exit 0 with matches, 1 with none, 66 when there is
no index, 65 when the file is not an index or has a newer schema.

cmarkfind.yaml names the index file (index_file) and its indexes' directory
(index_dir). It is the one the cmarkfind program reads, from the directory in
CMARKFIND_DIR, else .cmarkfind in the working directory, else cmarkfind in your
data directory; with no file there the index file is index.db in that last
directory. A directory chosen by CMARKFIND_DIR or .cmarkfind that has no
cmarkfind.yaml is exit 66, and a file that is wrong is exit 78. db: off in
cmarkbrowser's configuration file turns the index off, and cmarkfind.yaml is
then not read: S's two index set targets, F and the Indexer submenu are
greyed.

Text in an index comes from sites you do not control. A result shows it as text
only: it can make no link, image or terminal hyperlink of its own.

# SEE ALSO

cmarkbrowser(1), cmarkbrowser-search(7), cmarkbrowser-config(7), cmarkfind(1), cmarkfind-query(7)
