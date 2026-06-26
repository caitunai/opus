```markdown
# opus

A lightweight, high-performance command-line tool written in Go for encoding raw PCM audio to Opus format and decoding Opus files back to raw PCM. 

## Features

- **Encode**: Seamlessly convert raw PCM audio data into efficient Opus packets.
- **Decode**: Decode raw Opus packets back into uncompressed PCM audio.
- **Built with Cobra**: Features intuitive CLI commands, flags, and shell autocompletion.

---

## Installation

### From Source
Ensure you have Go (1.18+) installed. Clone the repository and build:

```bash
git clone [https://github.com/caitunai/opus.git](https://github.com/caitunai/opus.git)
cd opus
go build -o opus main.go

```

---

## Usage

```text
An opus encode and decode cli

Usage:
  opus [command]

Available Commands:
  completion  Generate the autocompletion script for the specified shell
  decode      Decode raw opus to raw pcm
  encode      Encode raw pcm to opus
  help        Help about any command

Flags:
  -h, --help     help for opus
  -t, --toggle   Help message for toggle

Use "opus [command] --help" for more information about a command.

```

### Examples

#### 1. Encoding Raw PCM to Opus

To encode a raw PCM file to Opus format:

```bash
opus encode input.pcm output.opus

```

*(Tip: Use `opus encode --help` to see additional parameters such as sample rate, channels, and bitrate configurations).*

#### 2. Decoding Opus to Raw PCM

To decode an Opus file back into raw PCM audio data:

```bash
opus decode input.opus output.pcm

```

#### 3. Shell Autocompletion

Generate completion scripts for Bash, Zsh, Fish, or PowerShell:

```bash
# For Zsh
source <(opus completion zsh)

```

---

## License

This project is licensed under the [MIT License](https://www.google.com/search?q=LICENSE).
