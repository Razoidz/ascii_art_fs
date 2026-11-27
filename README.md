# ASCII Art FS

A command-line program that renders text as ASCII art using one of three included banner styles: `standard`, `shadow`, or `thinkertoy`.

## Requirements

- Go 1.24.9 or later

## Usage

Run from the project directory:

```sh
go run . "Hello"
```

The banner style is optional and defaults to `standard`:

```sh
go run . "Hello" shadow
go run . "Hello" thinkertoy
```

The program also supports line breaks. Use the literal `\n` sequence to start a new line:

```sh
go run . "Hello\nworld"
```

Input characters outside the printable ASCII range are rendered as spaces.

The selected banner file (`standard.txt`, `shadow.txt`, or `thinkertoy.txt`) must be present in the current directory.

## Build

```sh
go build -o ascii-art-fs .
./ascii-art-fs "Hello" standard
```

