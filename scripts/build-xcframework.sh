#!/usr/bin/env bash
# Builds EndurocronOpenPGP.xcframework (iOS devices and the Apple-silicon simulator) with gomobile, then a zip and its
# SHA-256 for the release. Needs macOS with Xcode and the Go version in go.mod; gomobile and gobind are pinned as
# tools in go.mod (`go tool gomobile`).
#
#   scripts/build-xcframework.sh        ->  build/EndurocronOpenPGP.xcframework{,.zip,.zip.sha256}
set -euo pipefail
cd "$(dirname "$0")/.."
name=EndurocronOpenPGP
rm -rf build && mkdir -p build/bin

# gomobile bind runs gobind from PATH: build the pinned one.
go build -o build/bin/gobind golang.org/x/mobile/cmd/gobind
export PATH="$PWD/build/bin:$PATH"

# iOS 15 is the app's minimum (endurochron apps/mobile/iosApp/project.yml).
go tool gomobile bind -target=ios/arm64,iossimulator/arm64 -iosversion=15.0 -trimpath -ldflags="-s -w" \
    -o "build/$name.xcframework" ./pgp

(cd build && ditto -c -k --sequesterRsrc --keepParent "$name.xcframework" "$name.xcframework.zip")
(cd build && shasum -a 256 "$name.xcframework.zip" > "$name.xcframework.zip.sha256")
du -sh "build/$name.xcframework" "build/$name.xcframework.zip"
find "build/$name.xcframework" -name "$name" -type f -exec du -h {} \;
cat "build/$name.xcframework.zip.sha256"
