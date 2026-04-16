#!/usr/bin/env python3

import argparse
import hashlib
import pathlib
import re
import sys
import urllib.request


def sha256(url: str) -> str:
    request = urllib.request.Request(url, headers={"User-Agent": "wacli-release-bot"})
    digest = hashlib.sha256()
    with urllib.request.urlopen(request) as response:
        while True:
            chunk = response.read(1024 * 1024)
            if not chunk:
                break
            digest.update(chunk)
    return digest.hexdigest()


def replace_once(text: str, pattern: str, replacement: str) -> str:
    updated, count = re.subn(pattern, replacement, text, count=1, flags=re.MULTILINE | re.DOTALL)
    if count != 1:
        raise SystemExit(f"pattern not found exactly once: {pattern}")
    return updated


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--formula-path", required=True)
    parser.add_argument("--formula-name", default="wacli")
    parser.add_argument("--repository", required=True)
    parser.add_argument("--tag", required=True)
    args = parser.parse_args()

    version = args.tag[1:] if args.tag.startswith("v") else args.tag
    macos_url = (
        f"https://github.com/{args.repository}/releases/download/{args.tag}/"
        f"{args.formula_name}-macos-universal.tar.gz"
    )
    linux_url = f"https://github.com/{args.repository}/archive/refs/tags/{args.tag}.tar.gz"

    macos_sha = sha256(macos_url)
    linux_sha = sha256(linux_url)

    path = pathlib.Path(args.formula_path)
    text = path.read_text()

    text = replace_once(text, r'^(\s*version\s+")[^"]+("\s*)$', rf'\g<1>{version}\2')
    text = replace_once(
        text,
        r'(on_macos do\n(?:.*\n)*?\s+sha256\s+")[^"]+("\n\s*end)',
        rf'\g<1>{macos_sha}\2',
    )
    text = replace_once(
        text,
        r'(on_linux do\n(?:.*\n)*?\s+sha256\s+")[^"]+("\n\s+depends_on)',
        rf'\g<1>{linux_sha}\2',
    )

    path.write_text(text)
    print(f"updated {path} to {version}")
    print(f"macOS sha256: {macos_sha}")
    print(f"linux sha256: {linux_sha}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
