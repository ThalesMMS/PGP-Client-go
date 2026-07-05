#!/usr/bin/env sh
set -eu

if [ "$(uname -s)" != "Darwin" ]; then
  echo "macOS extension bundles can only be built on macOS" >&2
  exit 1
fi

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
cd "$ROOT"

OUTPUT_DIR=${1:-build/macos-extensions}
rm -rf "$OUTPUT_DIR"
mkdir -p "$OUTPUT_DIR"
EXTENSION_MAIN="$OUTPUT_DIR/ExtensionMain.m"

cat > "$EXTENSION_MAIN" <<'EOF'
#import <Foundation/Foundation.h>
extern int NSExtensionMain(int argc, char **argv);
int main(int argc, char **argv) { return NSExtensionMain(argc, argv); }
EOF

render_plist() {
  source=$1
  destination=$2
  target=$3
  bundle_id=$4

  sed \
    -e 's|$(DEVELOPMENT_LANGUAGE)|en|g' \
    -e "s|[$](EXECUTABLE_NAME)|$target|g" \
    -e "s|[$](PRODUCT_BUNDLE_IDENTIFIER)|$bundle_id|g" \
    -e 's|$(PRODUCT_BUNDLE_PACKAGE_TYPE)|XPC!|g' \
    -e "s|[$](PRODUCT_NAME)|$target|g" \
    -e 's|$(MARKETING_VERSION)|1.0.0|g' \
    -e 's|$(CURRENT_PROJECT_VERSION)|1|g' \
    -e 's|$(MACOSX_DEPLOYMENT_TARGET)|13.0|g' \
    -e "s|[$](PRODUCT_MODULE_NAME)|$target|g" \
    "$source" > "$destination"
}

build_extension() {
  target=$1
  bundle_id=$2
  shift 2

  bundle="$OUTPUT_DIR/$target.appex"
  mkdir -p "$bundle/Contents/MacOS" "$bundle/Contents/Resources"
  render_plist "macos/extensions/$target/Info.plist" "$bundle/Contents/Info.plist" "$target" "$bundle_id"
  if [ -d "macos/extensions/$target/Resources" ]; then
    cp -R "macos/extensions/$target/Resources"/. "$bundle/Contents/Resources/"
  fi
  cp "macos/extensions/$target/PrivacyInfo.xcprivacy" "$bundle/Contents/Resources/PrivacyInfo.xcprivacy"

  swiftc -emit-executable \
    -application-extension \
    -module-name "$target" \
    -o "$bundle/Contents/MacOS/$target" \
    "$EXTENSION_MAIN" \
    macos/extensions/Shared/*.swift \
    "macos/extensions/$target"/*.swift \
    "$@"
}

build_extension FinderSyncExtension com.thalesmms.pgpclientgo.findersync -framework Cocoa -framework FinderSync
build_extension QuickLookExtension com.thalesmms.pgpclientgo.quicklook -framework Cocoa -framework Quartz
build_extension ThumbnailExtension com.thalesmms.pgpclientgo.thumbnail -framework AppKit -framework QuickLookThumbnailing
build_extension ShareExtension com.thalesmms.pgpclientgo.share -framework Cocoa
