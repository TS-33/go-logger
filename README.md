# go-logger

A lightweight Go logging library with time-based file rotation and level filtering.

## Features

- **Log levels**: TRACE, DEBUG, INFO, WARN, ERROR with level filtering
- **File rotation**: Auto-rotate log files by year, month, day, hour, minute, or second
- **Console output**: Simple stdout logging
- **Zero external dependencies**: Standard library only

## Installation

```bash
go get github.com/TS-33/go-logger
```

## Quick Start

### Console Logger

```go
package main

import "github.com/TS-33/go-logger"

func main() {
    log := logger.NewConsoleLogger(logger.DEBUG)
    defer log.Close()

    log.Trace("this won't show (below DEBUG)")
    log.Debug("debug message: %v", 42)
    log.Info("hello %s", "world")
    log.Warn("something seems off")
    log.Error("failed: %v", "timeout")
}
```

Output:

```
[2026-05-23 22:00:00][Debug]:	debug message: 42
[2026-05-23 22:00:00][Info]:	hello world
[2026-05-23 22:00:00][Warn]:	something seems off
[2026-05-23 22:00:00][Error]:	failed: timeout
```

### File Logger (daily rotation)

```go
package main

import "github.com/TS-33/go-logger"

func main() {
    log := logger.NewFileLogger("/var/log/myapp", logger.INFO, logger.DAY)
    defer log.Close()

    log.Info("application started")
    log.Error("unexpected error: %v", err)
}
```

Creates files like `/var/log/myapp/2026-05-23.log`, auto-rotating daily.

### Time Division Options

| Constant   | File Pattern            |
|------------|-------------------------|
| `YEAR`     | `2026.log`              |
| `MONTH`    | `2026-05.log`           |
| `DAY`      | `2026-05-23.log`        |
| `HOUR`     | `2026-05-23-22.log`     |
| `MINUTE`   | `2026-05-23-22-30.log`  |
| `SECOND`   | `2026-05-23-22-30-15.log` |

## API

### Types

- `LogLevel` — log severity level (TRACE, DEBUG, INFO, WARN, ERROR)
- `DivideLevel` — file rotation granularity (YEAR, MONTH, DAY, HOUR, MINUTE, SECOND)
- `Logger` — interface with Trace/Debug/Info/Warn/Error/Close

### Constructors

- `NewFileLogger(dirPath string, lv LogLevel, dv DivideLevel) *FileLogger`
- `NewConsoleLogger(lv LogLevel) ConsoleLogger`
