from pathlib import Path
import subprocess
import tempfile
import unittest


SCRIPT = Path(__file__).resolve().parents[1] / "scripts" / "release_notes.sh"
CHANGELOG = """# Changelog

## Unreleased

- Not yet released.

## 0.2.0-alpha.1

- New thing.

## 0.1.0-alpha.1

- Old thing.
"""


class ReleaseNotes(unittest.TestCase):
    def notes(self, tag, changelog=CHANGELOG):
        with tempfile.TemporaryDirectory() as directory:
            (Path(directory) / "CHANGELOG.md").write_text(changelog)
            return subprocess.run(["sh", str(SCRIPT), tag], cwd=directory,
                                  capture_output=True, text=True, check=False)

    def test_only_the_tag_section_is_published(self):
        result = self.notes("v0.2.0-alpha.1")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("- New thing.", result.stdout)
        self.assertNotIn("Old thing", result.stdout)
        self.assertNotIn("Not yet released", result.stdout)

    def test_missing_or_empty_section_fails(self):
        self.assertNotEqual(self.notes("v0.3.0-alpha.1").returncode, 0)
        self.assertNotEqual(self.notes("v0.3.0-alpha.1", "## 0.3.0-alpha.1\n\n## 0.2.0\n- x\n").returncode, 0)

    def test_a_longer_version_is_not_a_match(self):
        self.assertNotEqual(self.notes("v0.2.0-alpha").returncode, 0)


if __name__ == "__main__":
    unittest.main()
