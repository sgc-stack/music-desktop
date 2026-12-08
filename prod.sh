#!/bin/bash
set -e
VERSION="2.0.6"
echo "🔖 当前构建版本: $VERSION"

# 公共环境变量只设置一次
export PKG_CONFIG_PATH="/opt/homebrew/lib/pkgconfig:/opt/homebrew/opt/libarchive/lib/pkgconfig"
export CGO_CFLAGS="$(pkg-config --cflags mpv)"
export CGO_LDFLAGS="$(pkg-config --libs mpv)"

echo "🚀 [1/8] 开始编译并打包 Wails 应用（注入版本号）..."
# 注意这里把 VERSION 传进去了
wails3 package GOOS=darwin EXTRA_TAGS=private_mac_apis VERSION=${VERSION}

APP="bin/music-desktop.app"
BIN="$APP/Contents/MacOS/music-desktop"
ZIP_NAME="music-desktop-darwin-arm64.zip"

if [ ! -d "$APP" ]; then
  echo "❌ 编译失败：找不到 $APP"
  exit 1
fi

echo "📦 [2/8] 提取并打包 mpv 相关动态库 (dylibbundler)..."
dylibbundler -cd -of -b \
  -x "$BIN" \
  -d "$APP/Contents/Frameworks" \
  -p "@executable_path/../Frameworks" \
  -s "$(brew --prefix)/lib"

echo "🧹 [3/8] 清理 libmpv.2.dylib 中的重复 LC_RPATH..."
LIB_MPV="$APP/Contents/Frameworks/libmpv.2.dylib"
if [ -f "$LIB_MPV" ]; then
  while install_name_tool -delete_rpath "@executable_path/../Frameworks/" "$LIB_MPV" 2>/dev/null; do :; done
fi

echo "🧹 [4/8] 清理主程序中的重复 LC_RPATH..."
while install_name_tool -delete_rpath "@executable_path/../Frameworks/" "$BIN" 2>/dev/null; do :; done

echo "🔏 [5/8] 重新进行 Ad-hoc 代码签名..."
# 因为 dylibbundler 和 install_name_tool 改变了包内容，必须重新签名
codesign --force --deep --sign - "$APP"

if ! codesign --verify --deep --strict "$APP"; then
    echo "❌ 签名校验失败，请检查！"
    exit 1
fi

echo "💿 [6/8] 生成 DMG 安装包..."
# 注意：如果你在这里用 wails3 task darwin:create:dmg，它可能依赖了 build 再次触发编译，
# 把之前的签名和动态库注入覆盖掉。如果 Taskfile 里 dmg 任务依赖 build，这里要把 VERSION 也传进去：
# wails3 task darwin:create:dmg VERSION=${VERSION}
# 或者如果你 Taskfile 里 dmg 只是调用 tool package --format dmg 不再编译，原样即可：
wails3 task darwin:create:dmg VERSION=${VERSION}

echo "🗜️ [7/8] 生成用于自动更新的 ZIP 压缩包..."
cd bin
# 清除旧文件
rm -f "$ZIP_NAME"
zip -r -q "$ZIP_NAME" music-desktop.app

echo "🔐 [8/8] 生成 SHA256SUMS 校验文件..."
# 将生成的 zip 的 SHA256 写入校验文件
shasum -a 256 "$ZIP_NAME" > SHA256SUMS
cd ..

echo "✅ 全部打包及校验流程顺利完成！"
echo "👉 你的 App 在: bin/music-desktop.app"
echo "👉 用于分发的 DMG 在: bin/ 目录下"
echo "👉 用于自动更新的 ZIP 在: bin/$ZIP_NAME"
echo "👉 校验文件在: bin/SHA256SUMS"
