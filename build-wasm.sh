#!/bin/bash

cd $(dirname "$0")
rm -rf bin/web
mkdir -p bin/web
cd app
env GOOS=js GOARCH=wasm go build -o ../bin/web/semitruck.wasm github.com/bhaeussermann/semitruck
cd ..
cp web/*.* bin/web
