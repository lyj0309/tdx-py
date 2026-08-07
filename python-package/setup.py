import os

import setuptools


with open("README.md", encoding="utf-8") as readme:
    long_description = readme.read()


class BinaryDistribution(setuptools.Distribution):
    def has_ext_modules(self) -> bool:
        return True


setuptools.setup(
    name="tdx-python",
    version=os.environ.get("TDX_PY_VERSION", "0.1.0"),
    description="Python 通达信 SDK",
    long_description=long_description,
    long_description_content_type="text/markdown",
    url="https://github.com/lyj0309/tdx-py",
    project_urls={
        "源代码": "https://github.com/lyj0309/tdx-py",
        "Go 核心": "https://github.com/lyj0309/tdx",
    },
    author="lyj0309",
    license="MIT",
    packages=setuptools.find_packages(),
    python_requires=">=3.12",
    classifiers=[
        "Programming Language :: Python :: 3",
        "Programming Language :: Python :: 3.12",
        "Programming Language :: Python :: 3.13",
        "Programming Language :: Python :: 3.14",
        "Operating System :: MacOS :: MacOS X",
        "Operating System :: Microsoft :: Windows",
        "Operating System :: POSIX :: Linux",
    ],
    include_package_data=True,
    package_data={"tdx_py": ["*.pyi", "py.typed"]},
    distclass=BinaryDistribution,
)
