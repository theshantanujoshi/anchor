"""Process-isolated PCRE2 interpreter with public native span APIs.
PCRE2 LIMIT verbs enforce match/depth/heap budgets; the parent kills on timeout.
"""
import json
import os
from pathlib import Path
import re
import sys

def runtime():
    explicit = os.environ.get("ANCHOR_PCRE2_PYTHON_PATH")
    roots = [Path(explicit)] if explicit else [p / "runtimes" / "python" for p in [Path.cwd(), *Path.cwd().parents]]
    for root in roots:
        if (root / "pcre2" / "__init__.py").is_file():
            sys.path.insert(0, str(root))
            break
    import pcre2
    if pcre2.__version__ != "0.7.1" or pcre2.__libpcre2_version__ != "10.47":
        raise ValueError("unsupported_pcre2_native_version")
    return pcre2

def main(q):
    api = runtime()
    source = q["pattern"]
    if "(*LIMIT_" in source or re.search(r"(?:^|[^\\])(?:\\\\)*\\C", source):
        return {"error": "unsupported_pcre2_control"}
    flags = q.get("flags", "")
    if any(f not in "imsxU" for f in flags) or len(set(flags)) != len(flags):
        return {"error": "invalid_pcre2_flags"}
    limits = q.get("limits") or {}
    match = limits.get("match", 1000000)
    depth = limits.get("depth", 1000)
    heap = limits.get("heap_kib", 32768)
    if not (1 <= match <= 10000000 and 1 <= depth <= 10000 and 1 <= heap <= 65536):
        return {"error": "invalid_pcre2_limit"}
    prefix = f"(*UTF)(*UCP)(*LF)(*LIMIT_MATCH={match})(*LIMIT_DEPTH={depth})(*LIMIT_HEAP={heap})"
    inline = "(?" + flags + ")" if flags else ""
    def compare_reference(block):
        value = block.value
        if isinstance(value, bytes):
            value = value.decode("ascii")
        if not isinstance(value, str) or not value.startswith("anchor:"):
            return api.CalloutReturn.ABORT
        _, target, shadow = value.split(":")
        original = block.group("__a" + target)
        candidate = block.group("__r" + shadow)
        if original is None or candidate is None:
            return api.CalloutReturn.FAIL
        a, b = original.decode("utf-8"), candidate.decode("utf-8")
        table = q.get("fold_map")
        if table:
            a, b = "".join(table.get(c, c) for c in a), "".join(table.get(c, c) for c in b)
        else:
            fold = lambda s: "".join(chr(ord(c) + 32) if "A" <= c <= "Z" else c for c in s)
            a, b = fold(a), fold(b)
        return api.CalloutReturn.PASS if a == b else api.CalloutReturn.FAIL
    try:
        pattern = api.compile((prefix + inline + source).encode("utf-8"), jit=False,
                              callout=compare_reference if q.get("project_references") else None)
    except api.PatternError as error:
        pos = getattr(error, "pos", None)
        offset = max(0, pos - len((prefix + inline).encode())) if isinstance(pos, int) else None
        return {"error": "invalid_pcre2_syntax", "error_offset": offset}
    result = {"valid": True, "captures": pattern.groups,
              "names": dict(pattern.groupindex), "runtime_version": api.__libpcre2_version__}
    if q["op"] == "parse":
        return result
    data = q.get("input", "").encode("utf-8")
    start = q.get("offset", 0)
    if start < 0 or start > len(data):
        return {"error": "invalid_offset"}
    try:
        found = pattern.fullmatch(data) if q["op"] == "full" else pattern.search(data, pos=start)
    except api.LibraryError as error:
        text = str(error).lower()
        kind = "heap" if "heap" in text else "depth" if "depth" in text else "match"
        return {"error": "pcre2_" + kind + "_limit" if "limit" in text else "pcre2_execution_failure"}
    result["spans"] = [list(found.span(i)) for i in range(pattern.groups + 1)] if found else None
    if found and q.get("project_references"):
        result["spans"] = [list(found.span(0))] + [list(found.span("__a" + str(i))) for i in range(1, q["original_captures"] + 1)]
    return result

try:
    request = json.loads(sys.stdin.buffer.read(8 * 1024 * 1024))
    response = main(request)
except (ImportError, ModuleNotFoundError):
    response = {"error": "pcre2_native_unavailable"}
except ValueError as error:
    response = {"error": str(error) if str(error) == "unsupported_pcre2_native_version" else "native_protocol"}
except Exception:
    response = {"error": "pcre2_execution_failure"}
sys.stdout.write(json.dumps(response, ensure_ascii=True))
