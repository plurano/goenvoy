#!/usr/bin/env bash
# Compare tracked copies of the opaque error redaction code and its traversal tests, and of the transport sanitizer and its network tests.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
python3 - "$HERE/go" <<'PY'
import os
import re
import subprocess
import sys
from itertools import zip_longest
from pathlib import Path


PACKAGE = re.compile(rb"([ \t]*)package(?=[ \t]|/\*)")
PACKAGE_NAME = re.compile(rb"[ \t]*[A-Za-z_\x80-\xff][A-Za-z_0-9\x80-\xff]*")
COMMENT_PREFIX = re.compile(rb"[ \t]*(/\*|//)")
WRAPPER = re.compile(rb"\bredactedError\b")
TRANSPORT = re.compile(rb"\b(?:transportCause|withheldError)\b")
CLOSE_ERROR = re.compile(rb"\bbodyCloseError\b")
CLOSE_START = b"// bodyCloseError "
TRANSPORT_START = b"// withheldError replaces"
TRANSPORT_LAST = re.compile(rb"func boundedTransport\(")
# Why: Semgrep rule fixtures stand in for the sanitizer and never ship.
FIXTURES = (Path("tools/semgrep"), Path("tools/codeql/test"))
NETWORK_TEST = b"func TestNetworkErrorKeepsKeyOut("
EXCEPTIONS = {
    Path("downloadclient/sabnzbd/redact.go"): "Separate legacy redaction implementation.",
}


def read_source(path):
    """Read physical lines as bytes, including their line endings."""
    try:
        with path.open("rb") as source:
            return list(enumerate(source, 1))
    except FileNotFoundError as error:
        raise ValueError(f"{path}:1: missing file") from error


def without_package(path, lines):
    """Remove the first code line's package clause and preserve surrounding bytes."""
    in_block = False
    for index, (number, line) in enumerate(lines):
        offset, in_block = after_leading_comments(line, in_block)
        if offset is None or not line[offset:].strip(b" \t\r\n"):
            continue
        clause = PACKAGE.match(line, offset)
        if clause:
            name_offset, _ = after_leading_comments(line, False, clause.end())
            name = PACKAGE_NAME.match(line, name_offset) if name_offset is not None else None
            if name:
                stripped = line[:clause.end(1)] + line[name.end():]
                return lines[:index] + [(number, stripped)] + lines[index + 1:]
        raise ValueError(f"{path}:{number}: missing package clause")
    raise ValueError(f"{path}:1: missing package clause")


def after_leading_comments(line, in_block, offset=0):
    """Return the first position outside leading comments and the block state."""
    for _ in range(len(line) + 1):
        if in_block:
            end = line.find(b"*/", offset)
            if end == -1:
                return None, True
            offset = end + 2
            in_block = False
        comment = COMMENT_PREFIX.match(line, offset)
        if comment is None:
            return offset, False
        if comment[1] == b"//":
            return None, False
        offset = comment.end()
        in_block = True
    return None, in_block


def compare(reference, baseline, candidate):
    """Report the first byte difference by its physical line in the candidate."""
    lines = read_source(candidate)
    contents = without_package(candidate, lines)
    for (_, expected), (number, actual) in zip_longest(baseline, contents, fillvalue=(None, None)):
        if expected != actual:
            number = number if number is not None else len(lines) + 1
            raise ValueError(f"{candidate}:{number}: differs from {reference}")


def check_exceptions(tracked):
    """Verify that each exception is tracked and declares the wrapper."""
    for path in EXCEPTIONS:
        if path not in tracked:
            raise ValueError(f"{path}:1: stale exception (path is not tracked)")
        read_source(path)
    result = subprocess.run(
        ["go", "-C", sys.argv[1], "run", "-p", "4", "./redactdecl", "redactedError",
         *(str(path.absolute()) for path in EXCEPTIONS)],
        capture_output=True, text=True, timeout=60, check=False,
    )
    if result.returncode != 0:
        raise ValueError(result.stderr.strip() or f"redactdecl exited {result.returncode}")
    for path, declares in zip(EXCEPTIONS, result.stdout.splitlines(), strict=True):
        if declares != "true":
            raise ValueError(f"{path}:1: stale exception (missing redactedError declaration)")


def discover_copies(tracked):
    """Collect tracked redaction copies and verify their parity test files."""
    copies = {}
    for path in tracked:
        if path in EXCEPTIONS or path.name.endswith("_test.go"):
            continue
        lines = read_source(path)
        if path.name == "redact.go":
            copies[path.parent] = lines
        elif any(WRAPPER.search(line) for _, line in lines):
            raise ValueError(f"{path}:1: redactedError reference outside the parity set")
    for directory in copies:
        test_path = directory / "redact_as_internal_test.go"
        if test_path not in tracked:
            raise ValueError(f"{test_path}:1: missing file in git index (untracked or missing parity test)")
    if len(copies) < 2:
        raise ValueError(f"found {len(copies)} redaction copies; need at least 2")
    return copies


def transport_region(path, lines):
    """Return the transport sanitizer lines of a copy: from the withheldError comment through the closing brace of boundedTransport."""
    start = next((index for index, (_, line) in enumerate(lines) if line.startswith(TRANSPORT_START)), None)
    last = next((index for index, (_, line) in enumerate(lines) if TRANSPORT_LAST.match(line)), None)
    if start is None or last is None or last < start:
        raise ValueError(f"{path}:1: transport sanitizer copy without withheldError comment before boundedTransport")
    close = next((index for index in range(last, len(lines)) if lines[index][1].rstrip(b"\r\n") == b"}"), None)
    if close is None:
        raise ValueError(f"{path}:{lines[last][0]}: boundedTransport without closing brace")
    return lines[start:close + 1]


def close_region(path, lines):
    """Return the close error block immediately preceding the transport sanitizer."""
    start = next((i for i, (_, line) in enumerate(lines) if line.startswith(CLOSE_START)), None)
    end = next((i for i, (_, line) in enumerate(lines) if line.startswith(TRANSPORT_START)), None)
    if start is None or end is None or start >= end:
        raise ValueError(f"{path}:1: missing bodyCloseError block before transport sanitizer")
    return lines[start:end]


def closing(lines, start, text):
    """Return the index of the first line from start that holds only text, or None."""
    return next((index for index in range(start, len(lines)) if lines[index][1].rstrip(b"\r\n") == text), None)


def network_region(path, lines):
    """Return the copied lines of a network test file: all after the import block except TestNetworkErrorKeepsKeyOut, which builds the module's own client."""
    imports = closing(lines, 0, b")")
    test = next((index for index, (_, line) in enumerate(lines) if line.startswith(NETWORK_TEST)), None)
    if imports is None or test is None or test < imports:
        raise ValueError(f"{path}:1: network tests without import block or TestNetworkErrorKeepsKeyOut")
    end = closing(lines, test, b"}")
    if end is None:
        raise ValueError(f"{path}:{lines[test][0]}: TestNetworkErrorKeepsKeyOut without closing brace")
    return lines[imports + 1:test] + lines[end + 1:]


def same_regions(copies, problem):
    """Refuse the first line in which a region differs from the first one."""
    (reference, baseline), *siblings = copies.items()
    for path, region in siblings:
        for (_, expected), (number, actual) in zip_longest(baseline, region, fillvalue=(None, None)):
            if expected != actual:
                number = number if number is not None else region[-1][0] + 1
                raise ValueError(f"{path}:{number}: {problem} from {reference}")


def check_transport(tracked):
    """Compare the transport sanitizer region of every tracked non-test Go file that names transportCause or withheldError, and the network tests beside it."""
    close_errors = {}
    copies = {}
    for path in tracked:
        if path.name.endswith("_test.go") or any(root in path.parents for root in FIXTURES):
            continue
        lines = read_source(path)
        if any(TRANSPORT.search(line) for _, line in lines):
            copies[path] = transport_region(path, lines)
        if any(CLOSE_ERROR.search(line) for _, line in lines):
            close_errors[path] = close_region(path, lines)
    if close_errors:
        if len(close_errors) < 2:
            raise ValueError("found 1 close error copy; need at least 2")
        same_regions(close_errors, "close error differs")
        print(f"redact-parity: {len(close_errors)} close error copies match")
    if not copies:
        return
    if len(copies) < 2:
        raise ValueError(f"found {len(copies)} transport sanitizer copies; need at least 2")
    same_regions(copies, "transport sanitizer differs")
    tests = {}
    for path in copies:
        test_path = path.parent / "network_redact_test.go"
        if test_path not in tracked:
            raise ValueError(f"{test_path}:1: missing file in git index (untracked or missing network tests)")
        tests[test_path] = network_region(test_path, read_source(test_path))
    same_regions(tests, "network tests differ")
    print(f"redact-parity: {len(copies)} transport sanitizer copies and their network tests match")


def check_parity():
    """Discover redaction copies in the index and compare their working-tree contents."""
    raw_paths = subprocess.check_output(
        ["git", "ls-files", "-z", "--", ":(glob)**/*.go"],
        timeout=60,
    ).split(b"\0")
    tracked = [Path(os.fsdecode(raw_path)) for raw_path in raw_paths if raw_path]
    check_exceptions(tracked)
    copies = discover_copies(tracked)

    first, *siblings = copies
    for filename in ("redact.go", "redact_as_internal_test.go"):
        reference = first / filename
        lines = copies[first] if filename == "redact.go" else read_source(reference)
        baseline = without_package(reference, lines)
        for directory in siblings:
            compare(reference, baseline, directory / filename)
    print(f"redact-parity: {len(copies)} redaction copies match")
    check_transport(tracked)


try:
    check_parity()
except (OSError, ValueError, subprocess.SubprocessError) as error:
    print(f"redact-parity: {error}", file=sys.stderr)
    sys.exit(1)
PY
