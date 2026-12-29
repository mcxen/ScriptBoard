"""Offline history tests with an isolated synthetic Git repository."""

import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest

from history import release_history, write_history


class HistoryTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.repo = Path(self.tmp.name) / "repo"
        self.repo.mkdir()
        self.git("init", "-q")
        self.git("config", "user.name", "Offline fixture")
        self.git("config", "user.email", "example@example.invalid")
        self.component = self.repo / "widgets" / "waterlog"
        self.component.mkdir(parents=True)
        self.unrelated = self.repo / "widgets" / "other"
        self.unrelated.mkdir()
        self.git("config", "commit.gpgsign", "false")
        self.git("config", "tag.gpgsign", "false")

    def git(self, *args, date="2026-12-01T09:00:00+00:00"):
        env = dict(os.environ, GIT_AUTHOR_DATE=date, GIT_COMMITTER_DATE=date)
        return subprocess.run(["git", "-C", str(self.repo), *args], check=True,
                              capture_output=True, env=env).stdout

    def snapshot(self, version, source, subject, date, annotated=False):
        (self.component / "widget.js").write_text(source + "\n", encoding="utf-8")
        self.git("add", "widgets/waterlog")
        self.git("commit", "-qm", subject, date=date)
        tag = "waterlog/v" + version
        if annotated:
            self.git("tag", "-a", tag, "-m", subject, date=date)
        else:
            self.git("tag", tag, date=date)
        return self.git("rev-parse", "HEAD").decode().strip()

    def test_scoped_adjacency_semver_and_deterministic_output(self):
        first = self.snapshot("1.0.0", "export const title = 'Home';",
                              "初始首页", "2026-12-01T09:00:00+00:00")
        second = self.snapshot("1.2.0", "export const title = 'Menu';",
                               "增加菜单栏", "2026-12-02T09:00:00+00:00")
        (self.unrelated / "widget.js").write_text("unrelated change", encoding="utf-8")
        self.git("add", "widgets/other")
        self.git("commit", "-qm", "Other component")
        self.git("tag", "other/v9.0.0")
        third = self.snapshot("1.10.0", "export const title = 'Detail';",
                              "增加详情页", "2026-12-10T09:00:00+00:00", annotated=True)
        self.git("tag", "waterlog/v2.0.0-rc.1")
        self.git("tag", "v9.9.9")
        # A dirty working tree cannot alter previously tagged releases.
        (self.component / "widget.js").write_text("not released", encoding="utf-8")

        index, patches = release_history(self.repo, "waterlog", "widgets/waterlog")
        versions = [r["version"] for r in index["releases"]]
        self.assertEqual(versions, ["1.10.0", "1.2.0", "1.0.0"])
        self.assertEqual([r["previous"] for r in index["releases"]], ["1.2.0", "1.0.0", None])
        self.assertEqual([r["sourceRevision"] for r in index["releases"]], [third, second, first])
        self.assertEqual([r["summary"] for r in index["releases"]], ["增加详情页", "增加菜单栏", "初始首页"])
        self.assertEqual(index["releases"][0]["date"], "2026-12-10")
        self.assertNotIn("diff", index["releases"][-1])
        for release in index["releases"][:-1]:
            patch = patches[release["diff"]]
            self.assertIn(b"widgets/waterlog/widget.js", patch)
            self.assertNotIn(b"widgets/other", patch)
            self.assertNotIn(b"not released", patch)
        self.assertIn(b"+export const title = 'Detail';",
                      patches["diffs/1.2.0-to-1.10.0.patch"])

        out1, out2 = Path(self.tmp.name) / "out1", Path(self.tmp.name) / "out2"
        write_history(out1, index, patches)
        cli = Path(__file__).with_name("history.py")
        subprocess.run([os.sys.executable, str(cli), "--repo", str(self.repo),
                        "--component", "waterlog", "--path", "widgets/waterlog",
                        "--output-dir", str(out2)], check=True, capture_output=True)
        self.assertEqual((out1 / "releases.json").read_bytes(), (out2 / "releases.json").read_bytes())
        self.assertEqual(json.loads((out1 / "releases.json").read_text()), index)
        for path, expected in patches.items():
            self.assertEqual((out1 / path).read_bytes(), expected)
            self.assertEqual((out2 / path).read_bytes(), expected)

    def test_lightweight_monorepo_tag_summary_uses_component_commit(self):
        self.snapshot("1.0.0", "a", "Waterlog release", "2026-12-01T09:00:00+00:00")
        (self.unrelated / "widget.js").write_text("other", encoding="utf-8")
        self.git("add", "widgets/other")
        self.git("commit", "-qm", "Unrelated update")
        self.git("tag", "waterlog/v1.0.1")
        index, patches = release_history(self.repo, "waterlog", "widgets/waterlog")
        self.assertEqual(index["releases"][0]["summary"], "Waterlog release")
        self.assertEqual(patches["diffs/1.0.0-to-1.0.1.patch"], b"")

    def test_per_repo_tags_are_explicit_and_empty_history_is_valid(self):
        self.snapshot("1.0.0", "a", "First", "2026-12-01T09:00:00+00:00")
        self.assertEqual(release_history(self.repo, "other")[0]["releases"], [])
        self.git("tag", "v2.3.0")
        index, patches = release_history(self.repo, "waterlog", repo_tags=True)
        self.assertEqual([r["tag"] for r in index["releases"]], ["v2.3.0"])
        self.assertEqual(patches, {})
        with self.assertRaises(ValueError):
            release_history(self.repo, "waterlog", "../outside")


if __name__ == "__main__":
    unittest.main()
