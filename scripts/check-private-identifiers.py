#!/usr/bin/env python3
"""Check source and distribution files for private build identifiers."""

import argparse
import io
import os
from pathlib import Path
import re
import subprocess
import sys
import tarfile
import tempfile
import zipfile


def identifiers():
    values = [os.environ.get("GITHUB_REPOSITORY_OWNER", "")]
    values.extend(re.split(r"[,;\n]+", os.environ.get("SWARM_FORBIDDEN_IDENTIFIERS", "")))
    return sorted({v.strip().lower() for v in values if v.strip()})


class Audit:
    def __init__(self, names):
        self.patterns = {name.encode(enc) for name in names
                         for enc in ("utf-8", "utf-16le", "utf-16be")}
        self.overlap = max((len(p) for p in self.patterns), default=1) - 1
        self.hits = 0

    def stream(self, stream, label):
        tail = b""
        while True:
            data = stream.read(1024 * 1024)
            if not data:
                return
            data = tail + data.lower()
            if any(p in data for p in self.patterns):
                self.hits += 1
                # Do not echo the matching text or personal identifiers.
                print(f"Privacy identifier found in {label}", file=sys.stderr)
                return
            tail = data[-self.overlap:] if self.overlap else b""

    def name(self, label):
        data = label.encode("utf-8", errors="replace")
        if any(p in data.lower() for p in self.patterns):
            self.hits += 1
            print("Privacy identifier found in a file name", file=sys.stderr)
            return "[redacted file name]"
        return label

    def command_stream(self, command, label):
        with tempfile.TemporaryFile() as output:
            subprocess.run(command, stdout=output, check=True)
            output.seek(0)
            self.stream(output, label)

    def file(self, path, label, packages=False):
        label = self.name(label)
        if path.is_symlink():
            self.stream(io.BytesIO(os.readlink(path).encode()), label + " (link)")
            return
        with path.open("rb") as stream:
            self.stream(stream, label)
        lower = path.name.lower()
        if lower.endswith((".zip", ".apk", ".jar")):
            with zipfile.ZipFile(path) as archive:
                for member in archive.infolist():
                    name = self.name(member.filename)
                    if not member.is_dir():
                        with archive.open(member) as stream:
                            self.stream(stream, label + ":" + name)
        elif lower.endswith((".tar.gz", ".tgz", ".tar.xz", ".tar.bz2", ".tar")):
            with tarfile.open(path, "r:*") as archive:
                for member in archive:
                    name = self.name(member.name)
                    if member.issym() or member.islnk():
                        self.stream(io.BytesIO(member.linkname.encode()), label + ":" + name)
                    elif member.isfile():
                        stream = archive.extractfile(member)
                        if stream is None:
                            raise ValueError(f"Unable to read {label}:{name}")
                        with stream:
                            self.stream(stream, label + ":" + name)
        elif packages and lower.endswith(".deb"):
            for option in ("--ctrl-tarfile", "--fsys-tarfile"):
                self.command_stream(["dpkg-deb", option, str(path)], label + ":" + option)
        elif packages and lower.endswith(".rpm"):
            self.command_stream(["rpm2cpio", str(path)], label + ":payload")
            self.command_stream(["rpm", "-qp", "--qf", "%{LICENSE} %{URL} %{PACKAGER}", str(path)], label + ":metadata")
        elif packages and lower.endswith("-setup.exe"):
            with tempfile.TemporaryDirectory() as work:
                subprocess.run(["innoextract", "--silent", "--extract",
                                "--output-dir", work, str(path)], check=True)
                for member in Path(work).rglob("*"):
                    if member.is_file() or member.is_symlink():
                        self.file(member, label + ":" + member.relative_to(work).as_posix())


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path)
    parser.add_argument("--artifacts", type=Path)
    args = parser.parse_args()
    names = identifiers()
    if not names or not (args.source or args.artifacts):
        parser.error("Provide identifiers through the environment and a scan directory.")
    audit = Audit(names)
    count = 0
    if args.source:
        root = args.source.resolve()
        tracked = subprocess.check_output(["git", "-C", str(root), "ls-files", "-z"])
        for entry in tracked.split(b"\0"):
            if not entry:
                continue
            relative = os.fsdecode(entry)
            audit.file(root / relative, relative)
            count += 1
    if args.artifacts:
        root = args.artifacts.resolve()
        for path in root.rglob("*"):
            if path.is_file() or path.is_symlink():
                audit.file(path, path.relative_to(root).as_posix(), packages=True)
                count += 1
    if not count:
        raise RuntimeError("No files were checked")
    print(f"Privacy audit: {count} files, {audit.hits} matches.")
    return int(audit.hits != 0)


if __name__ == "__main__":
    sys.exit(main())
