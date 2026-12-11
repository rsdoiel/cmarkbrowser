%cmarkbrowser-exit-status(7) user manual | version 0.0.9 f3098f7
% R. S. Doiel
% 2026-12-11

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
  something; import-bookmarks cannot read the file given. Or: the page is not Markdown (and not HTML), its front matter is not valid, or the
  file named is not text; or the index file is not an index file or is newer than this
  program reads.

66
: A file sync-bookmarks needs is not there; the file import-bookmarks names is
  not there, or export-bookmarks has no bookmarks file to read. Or: the page is not there (404 or 410), the path named does not exist, the
  directory named has no index.md, or find has no index to read. A directory
  chosen for cmarkfind, by CMARKFIND_DIR or .cmarkfind, has no cmarkfind.yaml.

69
: The server cannot be reached.

70
: A bug.

73
: The -debug file cannot be created, or export-bookmarks cannot write its file
  (one that is there already included).

74
: sync-bookmarks or import-bookmarks could not write.

75
: The index file is locked by another program; try again. For sync-bookmarks:
  BonBon is running and its file needs a change, or a file changed after the
  preview.

77
: The operating system refused access to the path named.

78
: A configuration file, cmarkbrowser.yaml or cmarkfind.yaml, is there and
  wrong. For sync-bookmarks: a workspace has no bonbon-bookmarks key.

# SEE ALSO

cmarkbrowser(1), cmarkbrowser-config(7)
