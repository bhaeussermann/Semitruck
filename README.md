# Semitruck

A simple top-down game written in Go using the [Ebitengine](ebitengine.org) game engine.

## Usage

### Run in a window

To run the program, execute the following command from the repository root:

```
cd app && go run main.go
```

### Build to run in a browser

The program can be built into a WebAssembly binary for running in a browser:

- Ensure you have `wasmserve` installed. Check by executing `wasmserve -h`. To install `wasmserve` execute the following command:
```
go install github.com/hajimehoshi/wasmserve@latest
```
- Build the program into a WebAssembly binary by executing the *build-wasm.sh* script:
```
./build-wasm.sh
```
- Change to the *bin/web* directory and execute `wasmserve`:
```
cd bin/web
wasmserve
```
- Browse to `localhost:8080` in the browser.
