#!/bin/bash
set -e

# Install Go
GO_VERSION="1.26.1"
curl -sL "https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz" | tar -xz -C $HOME
mv $HOME/go $HOME/golang
export PATH="$HOME/golang/bin:$PATH"

cd $(dirname "$0")
./build-wasm.sh
