#!/usr/bin/env python3
"""Pixel-level sanity check for a built example site's generated icons.

Fails loudly on the exact failure mode we hit during development: a
corrupted/flat-color image that still passes a "file exists, build exited 0"
check.
"""
import sys
import glob
from PIL import Image

MIN_BYTES = 300
MASKED_SIZES = {16, 32}


def check(pattern):
    files = sorted(glob.glob(pattern))
    if not files:
        print(f"FAIL  no files matched {pattern}")
        return False
    ok = True
    for path in files:
        size_bytes = __import__("os").path.getsize(path)
        im = Image.open(path).convert("RGBA")
        w, h = im.size
        corner = im.getpixel((0, 0))
        center = im.getpixel((w // 2, h // 2))
        flat = corner == center
        too_small = size_bytes < MIN_BYTES
        not_masked = w in MASKED_SIZES and corner[3] != 0
        fail = flat or too_small or not_masked
        status = "FAIL" if fail else "ok"
        if status == "FAIL":
            ok = False
        reason = " not_masked" if not_masked else ""
        print(f"{status:4}  {path}  {w}x{h}  {size_bytes}B  corner={corner}  center={center}{reason}")
    return ok


if __name__ == "__main__":
    out_dir = sys.argv[1]
    passed = check(f"{out_dir}/images/*.png")
    sys.exit(0 if passed else 1)
