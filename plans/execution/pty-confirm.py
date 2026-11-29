#!/usr/bin/env python3
"""pty-confirm.py — run one owner command under a pty, answering the
human checkpoint automatically. TEST-ONLY: for throwaway-root lab and
demo scripts. Never point this at the live development root: on live
roots the human owner types the confirmation in their own terminal.
Usage: pty-confirm.py <tracker-command...> (with TRACKER_CREDENTIAL set)
"""
import os
import pty
import re
import sys

seen = []
answered = []


PROMPTS = [
    (rb"Type: confirm ([0-9a-f]{12})", lambda m: b"confirm " + m.group(1)),
    (rb"Type the project name to confirm deletion: (\S+)", lambda m: m.group(1)),
    (rb"Type the project name to confirm source update: (\S+)", lambda m: m.group(1)),
    (rb"Type (DELETE OWNER HISTORY) to proceed", lambda m: m.group(1)),
]


def master_read(fd):
    data = os.read(fd, 65536)
    seen.append(data)
    blob = b"".join(seen)
    # Answer every distinct prompt type at most once, in whatever order
    # the child presents them (echoes never re-match: each pattern
    # requires its full prompt prefix).
    for i, (pat, build) in enumerate(PROMPTS):
        if i in answered:
            continue
        ms = list(re.finditer(pat, blob))
        if ms:
            answered.append(i)
            os.write(fd, build(ms[-1]) + b"\n")
    return data


def main(argv):
    if not argv:
        print("usage: pty-confirm.py <command...>", file=sys.stderr)
        return 2
    try:
        status = pty.spawn(argv, master_read)
    except OSError as e:
        print(f"pty-confirm: pty failed: {e}", file=sys.stderr)
        return 1
    code = os.waitstatus_to_exitcode(status)
    blob = b"".join(seen)
    if b"owner action refused" in blob or b"refusing" in blob:
        return 1
    return code


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
