#!/bin/sh
# Build the 32-bit and 64-bit Windows executables.
# Run from the repository root (the directory that contains go.mod).
set -e
cd "$(dirname "$0")"

GO=${GO:-go}

# 1. Generate the resource object files (icon, manifest, version info).
#    go-winres v0.3.3 was used for the released build:
#        go install github.com/tc-hib/go-winres@v0.3.3
#    It reads winres/winres.json and writes rsrc_windows_386.syso and
#    rsrc_windows_amd64.syso into the current directory.
if command -v go-winres >/dev/null 2>&1; then
	go-winres make
else
	echo "go-winres not found: building without icon, manifest and version info" >&2
fi

# 2. Build. CGO must stay off: the program uses only the Go standard library
#    and direct syscalls, so the result is a single self-contained .exe.
export CGO_ENABLED=0
export GOOS=windows
mkdir -p dist

echo "--- building 386"
GOARCH=386 "$GO" build -trimpath -ldflags "-s -w -H windowsgui" -o "dist/Sigma Auto Shutdown 1.1.0.exe" .

echo "--- building amd64"
GOARCH=amd64 "$GO" build -trimpath -ldflags "-s -w -H windowsgui" -o "dist/Sigma Auto Shutdown 1.1.0 (x64).exe" .

ls -l dist
