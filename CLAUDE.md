# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Development Commands

### Environment Setup
```bash
# Create environment file (Linux)
cp .env.example .env
source .env

# Create environment file (Windows)
copy .env.example.bat .env.bat
.env.bat
```

### Running the Application
```bash
# Basic run
go run main.go

# Development with hot reload (requires Air)
go install github.com/air-verse/air@latest
air

# Docker
docker-compose up --build
```

### Testing
```bash
# Run existing tests (misc handlers only currently)
go test ./handlers/misc

# Run all tests
go test ./...
```

### Protocol Buffers
```bash
# Regenerate gRPC code from proto files
protoc --go_out=. --go_opt=paths=source_relative \
  --go-grpc_out=. --go-grpc_opt=paths=source_relative \
  download-grpc/arp.proto
```

### Build and Dependencies
```bash
# Install dependencies
go mod tidy

# Build binary
go build -o tmp/main main.go
```

## Architecture Overview

This is a Go-based gRPC API service for AR (Accounts Receivable) workflow management and data export. The application provides file download capabilities for different data types in CSV and Excel formats.

### Core Components

- **gRPC Server**: Main service defined in `main.go` implementing the `DownloadArAgingService`
- **Database Layer**: MySQL connection management in `database_connection/` with connection pooling
- **Configuration**: Environment-based config loading in `config/config.go`
- **Handler Modules**: Organized by functionality in `handlers/`

### Handler Structure
- `handlers/download/`: Balance and AR aging data export
- `handlers/workflows/`: Workflow data processing and export
- `handlers/tasks/`: Task inbox functionality
- `handlers/workflows_templates/`: Workflow template management
- `handlers/misc/`: Utility functions and helpers

### Key Features
- Multi-format export (CSV/Excel) for different data types
- Database connection with custom MySQL session settings
- gRPC-based architecture for efficient data transfer
- Modular handler design for different business domains

### Environment Variables Required
- `SERVER_ADDRESS`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_HOST`, `DB_PORT`, `GRPC_PORT`
- See `.env.example` for complete configuration template

### Database Configuration
The application automatically configures MySQL sessions with:
- `group_concat_max_len = 1000000` for large concatenations
- Disabled `ONLY_FULL_GROUP_BY` mode for flexible queries
- Connection pooling (max 10 open, 3 idle, 5min lifetime)