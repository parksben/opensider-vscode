# OpenSider for VS Code — development

Developer notes. The user-facing product page is [README.md](../../../../README.md); the Chinese one is [README.zh-CN.md](../../../../README.zh-CN.md).

## Build

```sh
go build ./...                       # Go host
cd packages/extension
npm install
npm run build                        # extension + side panel
npx tsc --noEmit                     # typecheck
```

Press F5 in VS Code to launch an Extension Development Host. Set `OPENSIDER_VSCODE_HOST` to point at a different host binary.

## Release (local)

Build the six target-specific VSIX files locally; each package must contain the matching Go host binary (`darwin-arm64`, `darwin-x64`, `linux-arm64`, `linux-x64`, `win32-arm64`, or `win32-x64`). Keep `packages/extension/package.json`'s version equal to the `v*` tag and generate `SHA256SUMS` for the six VSIX assets. Write a hand-written 2–3 line English release summary and confirm it before publishing.

The tag-triggered GitHub Actions workflow is not the release path. Disable `release.yml` before pushing the tag, publish the locally built assets with `gh release create`, then re-enable the workflow.

Darwin host binaries need cgo for the permission Helper and must pin the deployment target to macOS 13.0 (matching the Helper `LSMinimumSystemVersion`); without `MACOSX_DEPLOYMENT_TARGET` a newer build machine's SDK produces a binary that LaunchServices rejects on older macOS with `-10825`:

```sh
tag=v0.4.9
ldflags="-X opensidervscode/internal/version.Version=$tag"
# darwin arm64 / x64 (CGO_ENABLED=1, deployment target 13.0)
GOOS=darwin GOARCH=arm64 CGO_ENABLED=1 MACOSX_DEPLOYMENT_TARGET=13.0 \
  go build -ldflags "$ldflags" -o packages/extension/bin/opensider-vscode-host ./cmd/opensider-vscode-host
GOOS=darwin GOARCH=amd64 CGO_ENABLED=1 MACOSX_DEPLOYMENT_TARGET=13.0 CC="clang -arch x86_64" \
  go build -ldflags "$ldflags" -o packages/extension/bin/opensider-vscode-host ./cmd/opensider-vscode-host
otool -l packages/extension/bin/opensider-vscode-host | grep -A3 LC_BUILD_VERSION  # minos must be <= 13.0
# linux x64/arm64 and windows x64/arm64 build with CGO_ENABLED=0 into the same bin path
# For each target, remove other files in packages/extension/bin first, then run:
(cd packages/extension && npx vsce package --allow-missing-repository --target <target> --out ../../dist-release/opensider-vscode-<target>.vsix)
cd dist-release && shasum -a 256 opensider-vscode-*.vsix > SHA256SUMS
```

If the darwin build prints "object file ... was built for newer 'macOS' version" warnings, clear the build cache (`go clean -cache`) and rebuild so cgo objects are generated with the 13.0 target. Each VSIX must contain only the matching target host binary under `extension/bin/`.

## README screenshots

The screenshots are the real side panel, not mockups. From `packages/extension`, start Vite and open `src/sidepanel/shots.html?scene=setup`, `agents`, `chat`, `composer`, `queue`, or `continue`, with `&lang=en` or `&lang=zh`. Capture at 1120×700 @2x into `packages/extension/media/readme/{en,zh}/`. That page is not packaged into the extension.

## README banner

The GitHub READMEs reference `docs/banner.svg`. The packaged README references `packages/extension/media/readme/banner.png`, because vsce rejects SVG images in a README. The SVG is the source; the PNG is derived from it.

```sh
python3 scripts/generate_banner.py          # writes docs/banner.svg
"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --headless=new \
  --default-background-color=00000000 --window-size=1600,488 \
  --force-device-scale-factor=2 \
  --screenshot=packages/extension/media/readme/banner.png "file://$PWD/docs/banner.svg"
```

Layout, colours and copy live in `scripts/generate_banner.py`; the third-party vector marks it reads are in `scripts/brand/` (see `scripts/brand/README.md` for sources and trademark notes). The side-panel screenshots above are PNG too.

