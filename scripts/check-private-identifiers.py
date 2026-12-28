#!/usr/bin/env python3
"""Check source and distribution files for private build identifiers."""

import argparse
import codecs
import hashlib
import io
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tarfile
import tempfile
import unicodedata
import zipfile


# Bound the memory used by a malicious or malformed combining sequence.
MAX_COMBINING_SEQUENCE = 65536
READ_SIZE = 1024 * 1024


def fold_identifier(value):
    """Compatibility-decompose, casefold and canonical-order Unicode text."""
    if value.isascii():
        return value.lower()
    return unicodedata.normalize(
        "NFKD", unicodedata.normalize("NFKD", value).casefold())


def identifiers():
    values = [os.environ.get("GITHUB_REPOSITORY_OWNER", "")]
    values.extend(re.split(r"[,;\n]+", os.environ.get("SWARM_FORBIDDEN_IDENTIFIERS", "")))
    return sorted({v.strip() for v in values if v.strip()})


class DecompositionStream:
    """Emit complete NFKD segments; preserve canonical order across reads."""

    def __init__(self):
        self.pending = ""

    def feed(self, text, final=False):
        if not text and not final:
            return ""
        value = self.pending + text
        if not value.isascii():
            value = unicodedata.normalize("NFKD", value)
        if final:
            self.pending = ""
            return value
        # NFKD never composes across a starter (combining class zero).
        boundary = len(value) - 1
        while boundary >= 0 and unicodedata.combining(value[boundary]):
            boundary -= 1
        boundary = max(0, boundary)
        self.pending = value[boundary:]
        if len(self.pending) > MAX_COMBINING_SEQUENCE:
            raise ValueError("Unicode combining sequence exceeds the scanner limit")
        return value[:boundary]


class UnicodeSearchStream:
    """Decode arbitrary bytes without joining text across invalid sequences."""

    def __init__(self, encoding, offset, names, overlap):
        self.decoder = codecs.getincrementaldecoder(encoding)(errors="replace")
        self.offset = offset
        self.first = DecompositionStream()
        self.second = DecompositionStream()
        self.names = names
        self.overlap = overlap
        self.tail = ""

    def feed(self, data, final=False):
        if self.offset:
            skip = min(self.offset, len(data))
            data = data[skip:]
            self.offset -= skip
        text = self.decoder.decode(data, final=final)
        folded = self.first.feed(text, final=final).casefold()
        normalized = self.second.feed(folded, final=final)
        if not normalized:
            return False
        value = self.tail + normalized
        if any(name in value for name in self.names):
            return True
        self.tail = value[-self.overlap:] if self.overlap else ""
        return False


class Audit:
    def __init__(self, names, proof_dir=None):
        self.names = tuple(sorted({fold_identifier(name) for name in names if name}))
        self.text_overlap = max((len(name) for name in self.names), default=1) - 1
        # Preserve the fast byte search for ASCII identifiers only. Applying
        # bytes.lower() to an encoded non-ASCII character corrupts UTF-16.
        self.ascii_patterns = {
            name.encode(enc) for name in self.names if name.isascii()
            for enc in ("utf-8", "utf-16le", "utf-16be")
        }
        self.byte_overlap = max((len(p) for p in self.ascii_patterns), default=1) - 1
        # Exact byte matches also protect non-ASCII identifiers embedded at
        # arbitrary offsets in executables and other binary files.
        self.exact_patterns = {
            name.encode(enc) for name in names if not name.isascii()
            for enc in ("utf-8", "utf-16le", "utf-16be")
        }
        self.byte_overlap = max(self.byte_overlap,
                                max((len(p) for p in self.exact_patterns), default=1) - 1)
        self.hits = 0
        self.proof_dir = proof_dir

    def stream(self, stream, label):
        tail = b""
        readers = [
            UnicodeSearchStream(enc, offset, self.names, self.text_overlap)
            for enc, offset in (("utf-8", 0), ("utf-16le", 0), ("utf-16le", 1),
                                ("utf-16be", 0), ("utf-16be", 1))
        ]
        while True:
            data = stream.read(READ_SIZE)
            final = not data
            if data:
                window = tail + data
                lowered = window.lower()
                hit = (any(p in lowered for p in self.ascii_patterns)
                       or any(p in window for p in self.exact_patterns))
                tail = window[-self.byte_overlap:] if self.byte_overlap else b""
            else:
                hit = False
            if hit or any(reader.feed(data, final=final) for reader in readers):
                self.hits += 1
                # Do not echo the matching text or personal identifiers.
                print(f"Privacy identifier found in {label}", file=sys.stderr)
                return
            if final:
                return

    def name(self, label):
        value = fold_identifier(label)
        if any(name in value for name in self.names):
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
            if self.proof_dir is not None:
                proof = self.proof_dir / (path.name + ".privacy.json")
                metadata = json.loads(proof.read_text(encoding="utf-8"))
                portable = path.with_name(path.name.replace("-setup.exe", ".zip"))
                if (metadata.get("installer") != path.name
                        or metadata.get("installer_sha256") != digest_path(path)
                        or metadata.get("portable") != portable.name
                        or metadata.get("portable_sha256") != digest_path(portable)
                        or not isinstance(metadata.get("payload_files_verified"), int)
                        or metadata["payload_files_verified"] <= 0):
                    raise ValueError(f"Missing or mismatched Windows installer audit: {label}")
                return
            with tempfile.TemporaryDirectory() as work:
                subprocess.run(["innoextract", "--silent", "--extract",
                                "--output-dir", work, str(path)], check=True)
                for member in Path(work).rglob("*"):
                    if member.is_file() or member.is_symlink():
                        self.file(member, label + ":" + member.relative_to(work).as_posix())


def digest_stream(stream):
    digest = hashlib.sha256()
    for chunk in iter(lambda: stream.read(1024 * 1024), b""):
        digest.update(chunk)
    return digest.hexdigest()


def digest_path(path):
    with path.open("rb") as stream:
        return digest_stream(stream)


def record_installer_proof(installer, portable, installed, proof_dir):
    root = installed.resolve()
    if not (root / "IamTheSwarm.exe").is_file():
        raise ValueError("The installer did not install the application")
    checked = 0
    with zipfile.ZipFile(portable) as archive:
        for member in archive.infolist():
            if member.is_dir():
                continue
            destination = (root / member.filename).resolve()
            if not destination.is_relative_to(root) or not destination.is_file():
                raise ValueError("Installer payload does not match the portable package")
            with archive.open(member) as stream:
                expected = digest_stream(stream)
            if digest_path(destination) != expected:
                raise ValueError("Installer payload differs from the portable package")
            checked += 1
    if not checked:
        raise ValueError("Portable package is empty")
    proof_dir.mkdir(parents=True, exist_ok=True)
    metadata = {
        "installer": installer.name,
        "installer_sha256": digest_path(installer),
        "portable": portable.name,
        "portable_sha256": digest_path(portable),
        "payload_files_verified": checked,
    }
    (proof_dir / (installer.name + ".privacy.json")).write_text(
        json.dumps(metadata, indent=2) + "\n", encoding="utf-8")
    print(f"Installer payload: {checked} files verified against the portable package.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path)
    parser.add_argument("--artifacts", type=Path)
    parser.add_argument("--installer-proof-dir", type=Path)
    parser.add_argument("--record-installer", nargs=3, type=Path, metavar=("SETUP_EXE", "PORTABLE_ZIP", "INSTALLED_DIR"))
    args = parser.parse_args()
    names = identifiers()
    if not names or not (args.source or args.artifacts):
        parser.error("Provide identifiers through the environment and a scan directory.")
    audit = Audit(names, args.installer_proof_dir)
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
    if audit.hits:
        return 1
    if args.record_installer:
        if args.installer_proof_dir is None or args.artifacts is None:
            parser.error("Recording an installer requires an artifact scan and proof directory.")
        installer, portable, installed = args.record_installer
        if not installed.resolve().is_relative_to(args.artifacts.resolve()):
            parser.error("Installed payload must be covered by the artifact scan.")
        record_installer_proof(installer, portable, installed, args.installer_proof_dir)
    return 0


if __name__ == "__main__":
    sys.exit(main())
