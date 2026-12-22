import io
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
import zipfile


class PublicationPathTests(unittest.TestCase):
    def test_source_archive_needs_every_committed_file(self):
        root = Path(__file__).resolve().parent.parent
        archive = subprocess.check_output(["git", "archive", "--format=zip", "HEAD"], cwd=root)
        with tempfile.TemporaryDirectory() as temporary:
            checkout = Path(temporary, "checkout")
            with zipfile.ZipFile(io.BytesIO(archive)) as source:
                source.extractall(checkout)
            for name in ("check-publication.py", "package-source.py"):
                (checkout / "scripts" / name).write_bytes((root / "scripts" / name).read_bytes())
            git = ["git", "-c", "user.name=test", "-c", "user.email=test@example.invalid"]

            def commit():
                subprocess.run([*git, "add", "--all"], cwd=checkout, check=True, capture_output=True)
                subprocess.run([*git, "commit", "--quiet", "-m", "test"], cwd=checkout, check=True)

            def package():
                return subprocess.run(
                    [sys.executable, "scripts/package-source.py", "--version", "0", "--output", temporary],
                    cwd=checkout, capture_output=True, encoding="utf-8",
                )

            subprocess.run(["git", "init", "--quiet"], cwd=checkout, check=True)
            commit()
            # Ignored and untracked local files must not hide a missing file or stop packaging.
            (checkout / ".git/info/exclude").write_text("CONTRIBUTING.md\n", encoding="utf-8")
            (checkout / "scratch.tmp").touch()
            subprocess.run(["git", "rm", "--quiet", "--cached", "CONTRIBUTING.md"], cwd=checkout, check=True)
            subprocess.run([*git, "commit", "--quiet", "-m", "test"], cwd=checkout, check=True)
            report = package()
            self.assertEqual(report.returncode, 1)
            self.assertIn("Missing public file: CONTRIBUTING.md", report.stderr)

            with (checkout / ".gitattributes").open("a", encoding="utf-8", newline="\n") as attributes:
                attributes.write("README.md export-ignore\n")
            commit()
            report = package()
            self.assertEqual(report.returncode, 1)
            self.assertIn("exactly the committed files", report.stderr)

    def test_packaged_document_with_unicode_and_spaces(self):
        root = Path(__file__).resolve().parent.parent
        archive = subprocess.check_output(["git", "archive", "--format=zip", "HEAD"], cwd=root)
        with tempfile.TemporaryDirectory() as temporary:
            checkout = Path(temporary)
            with zipfile.ZipFile(io.BytesIO(archive)) as source:
                source.extractall(checkout)
            script = checkout / "scripts/check-publication.py"
            script.write_bytes((root / "scripts/check-publication.py").read_bytes())
            document_name = "docs/Café release notes.txt"
            document = checkout / document_name
            document.write_text("Additional public documentation.\n", encoding="utf-8", newline="\n")
            with (checkout / "packaging/public-docs.txt").open("a", encoding="utf-8", newline="\n") as manifest:
                manifest.write(document_name + "\n")
            draft = checkout / "docs/Draft notes.txt"
            draft.write_text("Draft for removal.\n", encoding="utf-8", newline="\n")
            subprocess.run(["git", "init", "--quiet"], cwd=checkout, check=True)
            subprocess.run(["git", "config", "core.quotePath", "true"], cwd=checkout, check=True)
            subprocess.run(["git", "add", "--all"], cwd=checkout, check=True)
            draft.unlink()

            def run_check():
                return subprocess.run(
                    [sys.executable, str(script)], cwd=checkout, capture_output=True,
                    encoding="utf-8", env={**os.environ, "PYTHONIOENCODING": "utf-8"},
                )

            report = run_check()
            self.assertEqual(report.returncode, 0, report.stdout + report.stderr)

            document.write_bytes(b"\xff")
            report = run_check()
            self.assertEqual(report.returncode, 1, report.stdout + report.stderr)
            self.assertIn("Cannot inspect selected file: " + document_name, report.stdout)

            document.unlink()
            report = run_check()
            self.assertEqual(report.returncode, 1, report.stdout + report.stderr)
            self.assertIn("Invalid packaged documentation: " + document_name, report.stdout)
