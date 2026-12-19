#!/usr/bin/env python3
"""仓库自检：确保没有把数据、凭据、抓包样本提交进来。

用法：
    python scripts/scan_repo.py            # 扫描仓库根目录（脚本所在目录的上级）
    python scripts/scan_repo.py <目录>

退出码 0 表示干净，1 表示发现问题。CI 里直接跑这个脚本。
"""

from __future__ import annotations

import os
import re
import sys

# 这些扩展名/文件名不该出现在仓库里
FORBIDDEN_SUFFIX = (
    ".db", ".db-wal", ".db-shm", ".sqlite", ".sqlite3",
    ".exe", ".dll", ".so", ".dylib",
    ".log", ".pcap", ".pcapng", ".zip",
)
FORBIDDEN_NAME_PART = ("_payload.json", "testdata", "node_modules", "dist-original")

# 允许出现的 IP：本机回环 + RFC 5737 文档保留段 + 全零
ALLOWED_IP_PREFIX = ("127.", "0.0.0.0", "203.0.113.", "198.51.100.", "192.0.2.")

IPV4 = re.compile(r"\b(?:\d{1,3}\.){3}\d{1,3}\b")
EMAIL = re.compile(r"\b[\w.+-]+@[\w-]+\.[A-Za-z]{2,}\b")
SECRETISH = re.compile(
    r"(?i)\b(api[_-]?key|secret[_-]?key|access[_-]?token|client[_-]?secret|password)\b\s*[:=]\s*[\"'][^\"']{8,}[\"']"
)

SKIP_DIRS = {".git", ".github", "__pycache__"}
SKIP_FILES = {"scan_repo.py", "LICENSE"}


def iter_files(root: str):
    for base, dirs, files in os.walk(root):
        dirs[:] = [d for d in dirs if d not in SKIP_DIRS]
        for name in files:
            yield os.path.join(base, name)


def is_text(path: str) -> bool:
    if os.path.getsize(path) > 2_000_000:
        return False
    try:
        with open(path, "rb") as fh:
            chunk = fh.read(4096)
    except OSError:
        return False
    if b"\x00" in chunk:
        return False
    return True


def main() -> int:
    root = sys.argv[1] if len(sys.argv) > 1 else os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
    problems = []

    for path in iter_files(root):
        rel = os.path.relpath(path, root)
        name = os.path.basename(path).lower()

        if name.endswith(FORBIDDEN_SUFFIX) or any(p in rel.lower() for p in FORBIDDEN_NAME_PART):
            problems.append(f"[文件类型] {rel}")
            continue

        if os.path.basename(path) in SKIP_FILES or not is_text(path):
            continue

        try:
            with open(path, encoding="utf-8", errors="replace") as fh:
                text = fh.read()
        except OSError:
            continue

        for m in IPV4.finditer(text):
            ip = m.group(0)
            if not ip.startswith(ALLOWED_IP_PREFIX):
                line = text[: m.start()].count("\n") + 1
                problems.append(f"[IP] {rel}:{line} {ip}")

        for m in EMAIL.finditer(text):
            line = text[: m.start()].count("\n") + 1
            problems.append(f"[邮箱] {rel}:{line} {m.group(0)}")

        for m in SECRETISH.finditer(text):
            line = text[: m.start()].count("\n") + 1
            problems.append(f"[疑似密钥] {rel}:{line} {m.group(0)[:40]}…")

    if problems:
        print(f"发现 {len(problems)} 处问题：\n")
        for p in problems:
            print("  " + p)
        print("\n如果其中某些行是文档里的示例，请改成占位值（如 203.0.113.10 / example.com）。")
        return 1

    print("OK：未发现数据文件、真实 IP、邮箱或疑似密钥。")
    return 0


if __name__ == "__main__":
    sys.exit(main())
