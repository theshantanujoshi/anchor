"""Build the independent C ovector oracle from the locked wheel's PCRE2 source.
The runtime binding is not used to compile or execute the oracle.
On macOS use Xcode's SDK-aware Clang. Else install ziglang 0.15.1 to
.artifacts/toolchain, or pass a C compiler executable with --cc.
"""
import argparse
from pathlib import Path
import re
import shutil
import subprocess
import sys
args = argparse.ArgumentParser()
args.add_argument("--cc")
options = args.parse_args()
root = Path(__file__).resolve().parent.parent
source = root / "runtimes/python/src/libpcre2"
output = root / ".artifacts/pcre2-oracle-build"
output.mkdir(parents=True, exist_ok=True)
if not (source / "src/pcre2_compile.c").is_file():
    raise SystemExit("install locked native runtime sources first")
config = (source / "src/config.h.generic").read_text()
if '#define VERSION "10.47"' not in config:
    raise SystemExit("unexpected source version")
(output / "config.h").write_text(config)
shutil.copyfile(source / "src/pcre2.h.generic", output / "pcre2.h")
shutil.copyfile(source / "src/pcre2_chartables.c.dist", output / "pcre2_chartables.c")
cmake = (source / "CMakeLists.txt").read_text()
section = cmake.split("  PCRE2_SOURCES\n", 1)[1].split("\n)", 1)[0]
sources = [source / name for name in re.findall(r"  (src/\S+\.c)", section)]
sources.append(output / "pcre2_chartables.c")
if options.cc:
    compiler = [options.cc]
elif sys.platform == "darwin":
    # Resolve the installed SDK and libSystem through Apple's driver; Zig's
    # standalone Darwin linker does not automatically find that SDK's libc.
    compiler = ["xcrun", "--sdk", "macosx", "clang"]
else:
    compiler = [str(root / ".artifacts/toolchain/ziglang" / ("zig.exe" if sys.platform == "win32" else "zig")), "cc"]
binary = output / ("pcre2-oracle.exe" if sys.platform == "win32" else "pcre2-oracle")
command = compiler + ["-O2", "-DHAVE_CONFIG_H", "-DSUPPORT_UNICODE", "-DSUPPORT_PCRE2_8",
                      "-DPCRE2_CODE_UNIT_WIDTH=8", "-DPCRE2_STATIC", "-DHAVE_STDINT_H",
                      "-DHAVE_STDLIB_H", "-DHAVE_STRING_H", "-DHAVE_MEMMOVE",
                      "-I" + str(output), "-I" + str(source / "src"),
                      str(root / "tests/oracles/pcre2_native.c"),
                      *map(str, sources), "-o", str(binary)]
subprocess.run(command, cwd=root, check=True)
print(binary)
