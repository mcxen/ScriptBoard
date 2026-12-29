# SBA release history exporter (offline)

A deliberately small developer-side helper; it neither changes the worktree nor contacts a remote. No Git history is installed by the ScriptBoard host.

From a locally available repository with stable release tags such as `waterlog/v1.0.0` and `waterlog/v1.1.0`:

```sh
python3 tools/sba_history/history.py --repo /path/to/market --component waterlog \
    --path widgets/waterlog --output-dir /path/to/catalog/waterlog
```

For a separate repository dedicated to one component, pass `--repo-tags` to select tags like `v1.2.3` and omit `--path` (defaults to the entire repository). The v1 index accepts stable numeric `MAJOR.MINOR.PATCH` tags only; prereleases, build metadata, and unrelated tags are not indexed. All required tagged commits should be available locally.

Output example:

```
catalog/waterlog/
├── releases.json
└── diffs/
    └── 1.0.0-to-1.1.0.patch
```

The JSON contains `id`, `sourcePath`, and a newest-first `releases` list. Every entry has its tag, version, date, full tagged commit (`sourceRevision`), adjacent older version (`previous`, null for the earliest) and one-line `summary`. Every non-earliest entry also references its accompanying textual patch, even if the scoped trees are identical. Date uses the annotated-tag date or the lightweight tag's commit date; summary uses annotated release subject or the latest commit touching the component's source path. Tags sort by numeric version, not wall-clock time. Each patch compares the adjacent tagged commits (two-tree diff, not merge-base diff), filtered to the selected component directory. Binary changes are summarized by Git. Uncommitted edits do not enter an index or a patch.

Use a new output directory for each export or publish only files referenced in the new index. Keep these artifacts alongside your market listing or release catalog, **outside** the current .sba payload. A catalog viewer can display the version notes and link to a patch without needing Git at runtime.

Run the synthetic local tests in a temporary repository:

```sh
python3 -B -m unittest discover -s tools/sba_history -v
```
