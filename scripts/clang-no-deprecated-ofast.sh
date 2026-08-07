#!/bin/sh
exec clang -Wno-error=deprecated-ofast "$@"
