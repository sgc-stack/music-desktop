#!/bin/bash
PKG_CONFIG_PATH="/opt/homebrew/lib/pkgconfig:/opt/homebrew/opt/libarchive/lib/pkgconfig" \
CGO_CFLAGS="$(pkg-config --cflags mpv)" \
CGO_LDFLAGS="$(pkg-config --libs mpv)" \
EXTRA_TAGS=private_mac_apis wails3 dev
