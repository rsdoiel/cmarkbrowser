%cmarkbrowser-exit-status(7) user manual | version 0.0.6 33cc34a
% R. S. Doiel
% 2026-12-01

# NAME

cmarkbrowser-exit-status — what the exit codes mean

# DESCRIPTION

cmarkbrowser uses the exit codes of the workspace convention.

# EXIT STATUS

0
: Success.

1
: find matched nothing.

2
: Bad command line.

65
: sync-bookmarks cannot read a file, or cannot change it without losing
  something. Or: the page is not Markdown (and not HTML), its front matter is not valid, or the
  file named is not text; or the index file is not an index file or is newer than this
  program reads.

66
: A file sync-bookmarks needs is not there. Or: the page is not there (404 or 410), the path named does not exist, the
  directory named has no index.md, or find has no index to read.

69
: The server cannot be reached.

70
: A bug.

73
: The -debug file cannot be created.

74
: sync-bookmarks could not write.

75
: The index file is locked by another program; try again. For sync-bookmarks:
  BonBon is running and its file needs a change, or a file changed after the
  preview.

77
: The operating system refused access to the path named.

78
: The configuration file is there and wrong.

# SEE ALSO

cmarkbrowser(1), cmarkbrowser-config(7)
