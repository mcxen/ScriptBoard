"""Export a lightweight offline SBA release index from local Git tags."""

import argparse
import json
from pathlib import Path, PurePosixPath
import re
import subprocess
import sys


# Only stable component releases belong to the v1 history format.
VERSION = r"(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)"
COMPONENT_ID = re.compile(r"[a-zA-Z0-9][a-zA-Z0-9._-]*")


def git(repo, *args):
    return subprocess.run(
        ["git", "-C", str(repo), "--literal-pathspecs",
         "-c", "i18n.logOutputEncoding=UTF-8", *args],
        check=True, capture_output=True,
    ).stdout


def release_history(repo, component, component_path=".", repo_tags=False):
    """Return the metadata index and adjacent-release textual diff bytes.

    Volatile workspace state does not participate: every entry derives from a
    release tag, and each patch compares two tagged commit trees directly.
    """
    if not COMPONENT_ID.fullmatch(component):
        raise ValueError("component ID must be a simple nonempty identifier")
    relative = PurePosixPath(component_path)
    if relative.is_absolute() or ".." in relative.parts:
        raise ValueError("component path must be relative to the Git root")

    root = Path(git(repo, "rev-parse", "--show-toplevel").decode().strip())
    scope = relative.as_posix()
    prefix = "" if repo_tags else component + "/"
    tag_pattern = re.compile(re.escape(prefix) + "v(" + VERSION + ")")
    releases = []
    # creatordate uses tagger date for annotated tags and committer date for
    # lightweight tags. Prefer the tag subject only for an annotated release.
    rows = git(root, "for-each-ref",
               "--format=%(refname)%00%(objecttype)%00%(creatordate:iso8601-strict)%00%(subject)",
               "refs/tags").decode("utf-8").splitlines()
    for row in rows:
        ref, kind, date, subject = row.split("\x00", 3)
        tag = ref.removeprefix("refs/tags/")
        match = tag_pattern.fullmatch(tag)
        if not match:
            continue
        version = match.group(1)
        revision = git(root, "rev-parse", "--verify", ref + "^{commit}").decode().strip()
        if kind != "tag" or not subject.strip():
            subject = git(root, "log", "-1", "--format=%s", revision,
                          "--", scope).decode("utf-8").strip()
        releases.append({
            "version": version,
            "tag": tag,
            "date": date[:10],
            "sourceRevision": revision,
            "previous": None,
            "summary": subject.strip() or f"Release {version}",
        })
    releases.sort(key=lambda r: tuple(map(int, r["version"].split("."))), reverse=True)

    patches = {}
    for newest, older in zip(releases, releases[1:]):
        newest["previous"] = older["version"]
        name = f"diffs/{older['version']}-to-{newest['version']}.patch"
        newest["diff"] = name
        patches[name] = git(root, "diff", "--no-color", "--no-ext-diff",
                            "--no-textconv", "--no-renames",
                            "--diff-algorithm=myers", "--full-index",
                            "--src-prefix=a/", "--dst-prefix=b/",
                            older["sourceRevision"], newest["sourceRevision"],
                            "--", scope)
    return {"id": component, "sourcePath": scope, "releases": releases}, patches


def write_history(output_dir, index, patches):
    """Write a self-contained catalog and companion patches, not an SBA archive."""
    output_dir = Path(output_dir)
    output_dir.mkdir(parents=True, exist_ok=True)
    for relative, blob in patches.items():
        path = output_dir / relative
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(blob)
    content = json.dumps(index, ensure_ascii=False, indent=2) + "\n"
    (output_dir / "releases.json").write_text(content, encoding="utf-8", newline="\n")


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--repo", default=".", help="local Git working tree")
    parser.add_argument("--component", required=True, help="stable component ID")
    parser.add_argument("--path", default=".", help="component directory relative to repository root")
    parser.add_argument("--repo-tags", action="store_true",
                        help="use v1.2.3 tags instead of COMPONENT/v1.2.3")
    parser.add_argument("--output-dir", required=True,
                        help="catalog destination for releases.json and diffs/")
    args = parser.parse_args(argv)
    try:
        index, patches = release_history(args.repo, args.component, args.path, args.repo_tags)
        write_history(args.output_dir, index, patches)
    except (OSError, ValueError, subprocess.CalledProcessError) as error:
        print(f"sba history: {error}", file=sys.stderr)
        return 1
    print(f"Exported {len(index['releases'])} releases and {len(patches)} upgrade diffs.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
