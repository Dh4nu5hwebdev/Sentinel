
# Sentinel

**System Inspection & Integrity Verification Utility**

![Go](https://img.shields.io/badge/Language-Go-00ADD8?logo=go&logoColor=white)
![Platform](https://img.shields.io/badge/Platform-Windows-0078D4)
![Version](https://img.shields.io/badge/Version-v0.1-blue)
![Status](https://img.shields.io/badge/Status-In_Development-orange)

## Overview

Sentinel is a lightweight, modular command-line utility written in Go for automated system information collection and endpoint inspection.

The project explores operating system fundamentals, Windows Internals, structured data collection, and security automation through native Go packages and PowerShell integration.

## Current Features

- Operating system and architecture identification
- Logical CPU detection
- Process ID retrieval
- Hostname and working directory collection
- Windows edition, version, and build identification
- PowerShell and CIM integration
- Modular collector architecture
- Independent error handling

## Architecture

```mermaid
flowchart TD
    A[Sentinel CLI] --> B[Native Go Collector]
    A --> C[Windows Collector]
    B --> D[Runtime and OS Packages]
    C --> E[PowerShell and CIM]
    D --> F[Console Output]
    E --> F
```

## Technology Stack

| Technology | Purpose |
|---|---|
| Go | Core application |
| runtime | OS and CPU information |
| os | Host and process information |
| os/exec | External command execution |
| PowerShell | Windows system queries |
| CIM | Windows management information |

## Project Structure

```text
Sentinel/
├── main.go
├── system.go
├── windowsInfo.go
├── go.mod
├── .gitignore
└── README.md
```

## Getting Started

### Prerequisites

- Go
- Windows
- Windows PowerShell

### Installation

```bash
git clone https://github.com/Dh4nu5hwebdev/Sentinel.git
cd Sentinel
go run .
```

### Build

```bash
go build .
```

## Roadmap

### v0.1 — System Inspection
- [x] Native system information collection
- [x] Windows metadata collection
- [x] Modular CLI architecture

### v0.2 — Integrity and Reporting
- [ ] SHA-256 file integrity verification
- [ ] JSON reporting
- [ ] Unit testing

### v0.3 — Endpoint Visibility
- [ ] Process enumeration
- [ ] Network connection inspection
- [ ] Additional system metadata

### v0.4 — Cross-Platform Expansion
- [ ] Linux support
- [ ] macOS support
- [ ] Platform-specific collectors

## Current Limitations

- Windows-focused implementation
- Console-based reporting
- File integrity verification is not yet implemented
- No automated security verdicts or threat detection

## Purpose

Sentinel is developed as a learning-oriented security engineering project focused on system inspection, endpoint visibility, and defensive security automation.

## Author

Dhanush
