# Building Sigma Auto Shutdown 1.1.0

Single native Win32 executable. No installer, no BAT wrapper, no registry
writes, no network access. Only the Go standard library is used at runtime,
so the build needs nothing but the Go toolchain.

## Requirements

- **Go 1.20.14** (the released binaries were built with this version). Go 1.20
  is the last release that still runs on Windows 7; newer toolchains require
  Windows 10 APIs and drop Windows 7 support.
- **go-winres v0.3.3** — optional but required for the icon, the application
  manifest and the version info block:

  ```
  go install github.com/tc-hib/go-winres@v0.3.3
  ```

## Build

```
./build.sh
```

The script generates the resource objects with `go-winres make`, then builds:

```
GOOS=windows GOARCH=386   CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -H windowsgui" -o "dist/Sigma Auto Shutdown 1.1.0.exe" .
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -H windowsgui" -o "dist/Sigma Auto Shutdown 1.1.0 (x64).exe" .
```

`CGO_ENABLED=0` is required: the program talks to user32/gdi32/advapi32/shell32
through `syscall.NewLazyDLL`, so a static, self-contained binary is produced.

The 32-bit build runs on both 32-bit and 64-bit Windows. The x64 build is
provided for 64-bit systems that prefer a native binary.

## Resources

`winres/winres.json` describes the icon (6 sizes), the manifest
(`winres/app.manifest`: `asInvoker`, `supportedOS` Windows 7 through
Windows 11) and the version info (ProductName `Sigma Auto Shutdown`,
CompanyName `Sigma-4pc.com`, version 1.1.0.0).

`go-winres make` writes `rsrc_windows_386.syso` and `rsrc_windows_amd64.syso`
into the repository root; Go picks them up automatically. The `.syso` files are
generated artefacts and are not committed.

## Assets

The PNG files in `render/assets/` (gold and red buttons in four states each,
the power button, the logo, and the two flat social icons) are taken from the
original Sigma Auto Shutdown 1.0.0 release. They are the artwork of that
project and remain the property of Sigma-4pc.com; they are included here only
so the user interface can be rebuilt exactly as it ships. They are not licensed
for reuse in any other project.

The window is drawn as follows: every PNG is decoded at start-up and
alpha-composited into a 32-bit BGRA back buffer by plain Go code
(`render/render.go`); GDI is used only to draw the text on top of that buffer;
the finished frame is copied to the window with a single `BitBlt`. This keeps
the drawing path free of `AlphaBlend`, which silently fails on a DIB section on
some Windows versions.

## Preview without Windows

`preview/main.go` renders the same frame on any platform and writes it to a
PNG file, which is useful for checking the layout:

```
go run ./preview /tmp/frame.png
```

## Released binaries

Built with Go 1.20.14, `-trimpath -ldflags "-s -w -H windowsgui"`:

| File | Size | SHA-256 |
| --- | --- | --- |
| Sigma Auto Shutdown 1.1.0.exe | 1,733,120 | 5c872ab8d0a29ab02599d9a1fffee0556aeacbd4766a407e9681cc425814b6f0 |
| Sigma Auto Shutdown 1.1.0 (x64).exe | 1,790,464 | 5ed9943ccf458bbf8c315289dbe89653f8c1be229a762602f224ef6ff22e4d7e |
