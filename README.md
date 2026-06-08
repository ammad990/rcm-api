# workflows-api

API gRPC Endpoints on Go

## Quick Setup

Run the automated setup script to install all dependencies and configure the project:

```bash
./scripts/setup.sh
```

This script will:
- Check and install Go (version 1.24.0 or higher)
- Install Protocol Buffers compiler (protoc)
- Install gRPC Go tools (protoc-gen-go, protoc-gen-go-grpc)
- Install Air for hot reload development
- Check MySQL client installation
- Install Go dependencies
- Generate gRPC code from proto files
- Create environment configuration file

## Manual Setup

If you prefer to set up manually:

### Prerequisites

- Go 1.24.0 or higher
- Protocol Buffers compiler (protoc)
- MySQL client
- Git

### Installation Steps

1. Install Go dependencies:
```bash
go mod download
go mod tidy
```

2. Install gRPC Go tools:
```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

3. Install Air for hot reload (optional):
```bash
go install github.com/air-verse/air@latest
```

4. Generate gRPC code:
```bash
protoc --go_out=. --go_opt=paths=source_relative \
  --go-grpc_out=. --go-grpc_opt=paths=source_relative \
  download-grpc/arp.proto
```

## Configuration

Create a `.env` file using `.env.example` as a template for linux:

``` bash
SERVER_ADDRESS=127.0.0.1
DB_USER=db_arp_user
DB_PASSWORD=DevEnvPass
DB_NAME=db_arp
DB_HOST=127.0.0.1
DB_PORT=3306
GRPC_PORT=50051
```

Create a `.env.bat` file using `.env.example.bat` as a template for windows:

``` bash
SET SERVER_ADDRESS=127.0.0.1
SET DB_USER=root
SET DB_PASSWORD=123
SET DB_NAME=arp
SET DB_HOST=127.0.0.1
SET DB_PORT=3306
SET GRPC_PORT=50051
```

## Running the Project

### Development Mode (with hot reload)

Using [Air](https://github.com/air-verse/air) for automatic reloading:

```bash
# Linux/macOS
source .env && air

# Windows
.env.bat && air
```

### Production Mode

Load the environment variables and start the server:

```bash
# Linux/macOS
source .env && go run main.go

# Windows
.env.bat && go run main.go
```

### Build and Run

To create a binary:

```bash
go build -o tmp/main main.go
source .env && ./tmp/main
```

## API Endpoints

- POST /get-balances

## gRPC Endpoints

- Check arp.proto file for the gRPC endpoints

## Run the Project using Docker

- Copy the .env.example to .env and update the configurations
- docker-compose up --build

- The project will be running on http://127.0.0.1:50051/


### Regenerating gRPC Code

When proto files are updated, regenerate the gRPC code:

```bash
# Using the setup script
./scripts/setup.sh --generate-grpc

# Or manually
protoc --go_out=. --go_opt=paths=source_relative \
  --go-grpc_out=. --go-grpc_opt=paths=source_relative \
  download-grpc/arp.proto
```

## Testing

### Running Tests

Currently we have tests for miscellaneous functions:

```bash
# Run specific tests
go test ./handlers/misc

# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run tests with coverage
go test -cover ./...
```

### Adding Tests

When adding new functionality, ensure you add corresponding tests. Follow the existing test patterns in `handlers/misc/misc_test.go`.

## Troubleshooting

### Common Issues

1. **"protoc: command not found"**
   - Run `./scripts/setup.sh` to install protoc automatically
   - Or install manually: `brew install protobuf` (macOS) or `apt-get install protobuf-compiler` (Ubuntu)

2. **"protoc-gen-go: command not found"**
   - Ensure `$(go env GOPATH)/bin` is in your PATH
   - Run: `export PATH=$PATH:$(go env GOPATH)/bin`

3. **"permission denied" when running setup.sh**
   - Make the script executable: `chmod +x scripts/setup.sh`

4. **Database connection errors**
   - Ensure MySQL is running and accessible
   - Verify credentials in `.env` file
   - Check database name exists

5. **"Port already in use" error**
   - Change GRPC_PORT in `.env` file
   - Or stop the service using the port

### Getting Help

- Check the [CLAUDE.md](CLAUDE.md) file for project-specific guidance
- Review error logs for specific error messages and line numbers
- Ensure all prerequisites are installed by running `./scripts/setup.sh`
