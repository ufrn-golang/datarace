# Data Race in a Go Program

[![Go](https://img.shields.io/badge/Go-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

## 📃 Description

This repository contains a small [Go](https://go.dev) program that demonstrates a data race. It starts two goroutines that both increment the shared global variable `counter` 100,000 times without synchronization.

If every increment happened without interference, the final value would be `200000`. Since the increments are unsynchronized, they can overlap, and updates can be lost. The result can vary between runs and is not guaranteed to be `200000`.

## 📂 Repository Structure

```text
golang-datarace/
├── race.go
└── README.md
```

## 🚀 Getting started

### Prerequisites

Install Go 1.18 or later by following the instructions on the official [downloads page](https://go.dev/dl/). The program uses only the Go standard library.

### Running

From the repository root, run:

```sh
go run race.go
```

### Output Example

The program prints the observed counter and elapsed time. The counter value and timing may vary.

```plain
counter = 101172 (expected 200000)
execution time = 465.542µs
```

## 🔍 Detecting Data Races

Go includes a runtime data race detector. Build or run the program with the `-race` flag to instrument it:

```sh
go run -race race.go

# or
go build -race race.go
./race
```

The detector reports conflicting accesses that occur while the instrumented program runs. For this program, it should report a race involving `counter`, including the goroutines and source locations involved. A report looks similar to:

```text
==================
WARNING: DATA RACE
Read at 0x000104e5a4d0 by goroutine 8:
  main.main.func1()
      race.go:26 +0x88

Previous write at 0x000104e5a4d0 by goroutine 7:
  main.main.func1()
      race.go:26 +0xa0

Goroutine 8 (running) created at:
  main.main()
      race.go:23 +0x64

Goroutine 7 (running) created at:
  main.main()
      race.go:23 +0x64
...
==================
counter = 199082 (expected 200000)
execution time = 2.635042ms
Found 2 data race(s)
```

The exact report, counter value, and timing depend on the Go version, platform, and execution. A clean run does not prove that a program is race-free: the detector can only report races exercised during that run.
