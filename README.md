# ASCII Image Generator

A Go-based image to ASCII art converter with modular architecture supporting multiple input interfaces (REST API and CLI).

## Overview

This project converts images into ASCII art using different character sets, allowing width adjustments and various rendering styles.

## Architecture

The project follows Clean Architecture with clear separation of concerns:

```
hugo-tiyoda-ascii-image-generator/
├── cmd/                    # Application entry points
├── domain/                 # Business logic
│   ├── converter/         # ASCII conversion service
│   └── image/            # Image manipulation services
└── adapters/             # Interface adapters (future)
```

### Core Components

- **Image Loader**: Loads and processes images from base64 strings
- **Image Converter**: Converts images to ASCII representation
- **Adapter Pattern**: Ready for multiple interfaces (REST and CLI)

## Conversion Flow

The conversion process follows a simple and efficient pipeline:

```
INPUT (Base64) → LOAD → RESIZE → CONVERT → OUTPUT (ASCII)
```

### Flow Details

1. **LOAD**: Receives base64 image, decodes and validates
2. **RESIZE**: Internal resizing maintaining aspect ratio for ASCII characters
3. **CONVERT**: Converts pixels to ASCII characters using character sets
4. **RESPONSE**: Delivers result via chosen adapter

## Character Sets

Available ASCII art styles:

- **Standard**: ` .,-~:;=!*#$@`
- **Simple**: ` .:#@`
- **Detailed**: ` .'^\`",:;Il!i><~+_-?][}{1)(|/tfjrxnuvczXYUJCLQ0OZmwqpdbkhao*#MW&8%B@$`
- **Blocks**: ` ░▒▓█`
- **Braille**: `⠀⠁⠂⠃⠄⠅⠆⠇⡀⡁⡂⡃⡄⡅⡆⡇⣀⣁⣂⣃⣄⣅⣆⣇`

## Planned Interfaces

### REST API (Primary)
```http
POST /convert
Content-Type: application/json

{
  "image": "data:image/jpeg;base64,/9j/4AAQSkZJRgABAQEAYA...",
  "width": 80,
  "charset": "standard"
}
```

### CLI (Future)
```bash
ascii-converter --input image.jpg --width 80 --charset detailed
```

## Tech Stack

- **Go 1.25+**
- **golang.org/x/image**
- **Clean Architecture**
- **Adapter Pattern**

## Installation

```bash
git clone <repository-url>
cd hugo-tiyoda-ascii-image-generator
go mod tidy
go run cmd/main.go
```

## Roadmap

- [ ] Core domain logic (Loader + Converter) -> in progress
- [ ] REST API adapter
- [ ] CLI adapter
- [ ] Advanced configurations
- [ ] Unit and integration tests