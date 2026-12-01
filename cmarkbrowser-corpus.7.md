%cmarkbrowser-corpus(7) user manual | version 0.0.5 e40af7f
% R. S. Doiel
% 2026-11-28

# NAME

cmarkbrowser-corpus — your library of index sets: fill, download, refresh

# SYNOPSIS

cmarkbrowser -find QUERY [-corpus FILE]

# DESCRIPTION

The library is the set of indexes cmarkfind keeps on your machine in one SQLite
file, the corpus, searched offline. It holds three kinds of set. A filled set is
made by fetching a site's pages and indexing them here (F). A downloaded set is
a copy of an index a site publishes, kept whole; searching it sends the site
nothing. A referenced set keeps only the manifest of a published index, and each
search fetches index files from the site, which can show what you search for. The
Search menu's Library submenu shows the page Library Contents, one row per set
with its kind, generation, pages and when it was last checked.

S then Tab to Library searches every set together (see cmarkbrowser-search(7)).
Results are a page like any other, with numbered links, the matching text and a
count of the pages searched; b comes
back to it and runs the query again. The query is words, "phrases", AND, OR, NOT
and word*; anything else is searched as plain words.

When the set a result comes from has facets (the cmarkfind program defines them
with set fields), the results page lists them first, under Facets: each facet's
label, and under it its values with how many of the result's pages have each,
such as go (23). The hits follow under Results, numbered as before. A facet's
value is a link, and the links take the first numbers. Following one runs the
same query narrowed to that value, a results page with facets of its own, so
you can narrow again; b comes back to the page you left and runs its query
again. A set with no facets shows only the hits. -find prints the same page.

F builds the index set of the site being read from every page of the table of
contents that lists the page (a local site is built whole). It reads the whole
site each time, so a big site takes a while; the index set already there is kept
if the build fails. Nothing is added unless F is pressed. To keep a site up to
date from the command line, use the cmarkfind program.

The Search menu keeps the library up to date. Library > Download This Site's
Index asks first, with the size: download about N files, at least X, from HOST?
(the count is exact and the size a lower bound, since the page text files' sizes
are not listed). y downloads it; n or Esc fetches nothing. Library > Add This
Site's Index as Reference asks too, and says that each search will fetch files.
Library > Remove This Site's Index from Library deletes a downloaded or
referenced set after asking; it will not remove a set you filled.

Refresh This Site's Index checks the manifest first. An equal generation says it
is current and fetches no file; a newer one asks the download question; an older
one is refused as a rollback. A referenced set only has its manifest replaced.
Refresh All Library Indexes checks every downloaded and referenced set, asks once
for all the newer ones, refreshes each, and ends with counts (refreshed 2,
current 1, failed 1) and the first failure's reason. Filled sets are left alone;
the cmarkfind program refreshes those. A failed download or refresh leaves the
library as it was.

These write to the corpus file you share with the cmarkfind program and with
cmarkfind server. If another program has it locked the status line says the
corpus is busy; try again, and nothing is half done.

-find QUERY does the search with no browser: it prints the results page's
Markdown on standard output. Exit 0 with matches, 1 with none, 66 when there is
no corpus, 65 when the file is not a corpus or has a newer schema.

The file is named by -corpus FILE, else the corpus key of the configuration
file, else the CMARKFIND_DB variable, else cmarkfind's own default. -no-corpus
turns S's Library target, F and the library menu rows off. -corpus and
-no-corpus cannot be combined.

Text stored in the corpus comes from sites you do not control. A result shows it
as text only: it can make no link, image or terminal hyperlink of its own.

# SEE ALSO

cmarkbrowser(1), cmarkbrowser-search(7), cmarkbrowser-config(7), cmarkfind(1), cmarkfind-query(7)
