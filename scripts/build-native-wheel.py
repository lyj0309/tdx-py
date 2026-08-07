#!/usr/bin/env python3
from __future__ import annotations

import os
import platform
import shutil
import subprocess
import sys
import sysconfig
from pathlib import Path


ROOT_DIR = Path(__file__).resolve().parent.parent
OUTPUT_DIR = Path(os.environ.get("OUTPUT_DIR", ROOT_DIR / "build" / "native")).resolve()
NATIVE_DIR = OUTPUT_DIR / "tdx_py"
VERSION = os.environ.get("VERSION", "0.1.0")


def run(*args: str, cwd: Path = ROOT_DIR, env: dict[str, str] | None = None) -> None:
    subprocess.run(args, cwd=cwd, env=env, check=True)


def main() -> None:
    gopy = os.environ.get("GOPY", "gopy")
    if shutil.which("go") is None:
        raise RuntimeError("go is not available on PATH")
    if shutil.which(gopy) is None:
        raise RuntimeError(f"{gopy} is not available on PATH")

    import pybindgen  # noqa: F401

    NATIVE_DIR.mkdir(parents=True, exist_ok=True)
    if not (NATIVE_DIR / "go.mod").exists():
        run("go", "mod", "init", "github.com/lyj0309/tdx-py-bindings", cwd=NATIVE_DIR)
    run("go", "mod", "edit", "-go=1.23", cwd=NATIVE_DIR)
    run("go", "mod", "edit", "-require=github.com/go-python/gopy@v0.4.10", cwd=NATIVE_DIR)
    run("go", "mod", "edit", "-require=github.com/lyj0309/tdx-py@v0.0.0", cwd=NATIVE_DIR)
    run("go", "mod", "edit", f"-replace=github.com/lyj0309/tdx-py={ROOT_DIR}", cwd=NATIVE_DIR)
    run(
        "go",
        "mod",
        "edit",
        "-replace=github.com/injoyai/tdx=github.com/lyj0309/tdx@v0.0.85",
        cwd=NATIVE_DIR,
    )

    build_env = os.environ.copy()
    build_env.setdefault("CGO_ENABLED", "1")
    build_env.setdefault(
        "CGO_LDFLAGS_ALLOW",
        r"^(-Wl,.*|-fwrapv|-undefined|dynamic_lookup)$",
    )
    if sys.platform == "win32":
        build_env.setdefault("GOPY_INCLUDE", sysconfig.get_path("include"))
        build_env.setdefault("GOPY_LIBDIR", str(Path(sys.base_prefix) / "libs"))
        build_env.setdefault("GOPY_PYLIB", f"python{sys.version_info.major}{sys.version_info.minor}")
    elif sys.platform == "darwin":
        build_env.setdefault("CC", str(ROOT_DIR / "scripts" / "clang-no-deprecated-ofast.sh"))

    gopy_args = [
        gopy,
        "pkg",
        "-output",
        str(OUTPUT_DIR),
        "-vm",
        sys.executable,
        "-name",
        "tdx_py",
        "-rename",
        "-version",
        VERSION,
        "-author",
        "lyj0309",
        "-url",
        "https://github.com/lyj0309/tdx-py",
        "-desc",
        "Python 通达信 SDK",
        "github.com/lyj0309/tdx-py/api",
    ]
    if sys.platform not in ("win32", "darwin"):
        gopy_args.insert(gopy_args.index("-rename"), "-dynamic-link")
    run(*gopy_args, env=build_env)

    shutil.copy2(ROOT_DIR / "python-package" / "README.md", OUTPUT_DIR / "README.md")
    shutil.copy2(ROOT_DIR / "python-package" / "setup.py", OUTPUT_DIR / "setup.py")
    for name in ("__init__.py", "__init__.pyi", "models.py", "api.pyi", "py.typed"):
        shutil.copy2(ROOT_DIR / "python-package" / name, OUTPUT_DIR / "tdx_py" / name)

    package_env = os.environ.copy()
    package_env["TDX_PY_VERSION"] = VERSION
    run(sys.executable, "setup.py", "bdist_wheel", cwd=OUTPUT_DIR, env=package_env)
    if sys.platform == "darwin":
        wheels = list((OUTPUT_DIR / "dist").glob(f"tdx_python-{VERSION}-*.whl"))
        if len(wheels) != 1:
            raise RuntimeError(f"expected one macOS wheel, found {len(wheels)}")
        machine = platform.machine()
        if machine not in ("arm64", "x86_64"):
            raise RuntimeError(f"unsupported macOS architecture: {machine}")
        run(
            sys.executable,
            "-m",
            "wheel",
            "tags",
            f"--platform-tag=macosx_11_0_{machine}",
            "--remove",
            str(wheels[0]),
            cwd=OUTPUT_DIR,
        )


if __name__ == "__main__":
    main()
