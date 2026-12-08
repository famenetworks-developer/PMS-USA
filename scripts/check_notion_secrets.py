"""Fail without printing secret values when likely Notion credentials are tracked."""

import re
import subprocess
import sys


TOKEN = re.compile(rb"\bntn_[A-Za-z0-9]{20,}\b")
ASSIGNMENT = re.compile(
    rb"(?i)\b(?:NOTION_API_KEY|NOTION_API_TOKEN)\b\s*[:=]\s*['\"]?([^\s'\"#]+)"
)
PLACEHOLDERS = {b"", b"<token>", b"ntn_xxx", b"replace-me", b"placeholder"}


def git(*args):
    return subprocess.run(["git", *args], check=True, capture_output=True).stdout


def main():
    staged = "--staged" in sys.argv
    if staged:
        paths = git("diff", "--cached", "--name-only", "--diff-filter=ACMR", "-z").split(b"\0")
    else:
        paths = git("ls-files", "--cached", "--others", "--exclude-standard", "-z").split(b"\0")
    failed = []
    for raw_path in filter(None, paths):
        path = raw_path.decode("utf-8", "surrogateescape")
        try:
            content = git("show", ":" + path) if staged else open(path, "rb").read()
        except (OSError, subprocess.CalledProcessError):
            print(f"Could not scan {path}.", file=sys.stderr)
            return 1
        if b"\0" in content[:8192]:
            continue
        if TOKEN.search(content) or any(
            match.group(1).strip().lower() not in PLACEHOLDERS
            for match in ASSIGNMENT.finditer(content)
        ):
            failed.append(path)
    if failed:
        for path in failed:
            print(f"Possible Notion credential in {path}; remove it before committing.", file=sys.stderr)
        return 1
    print("Notion credential check passed.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
