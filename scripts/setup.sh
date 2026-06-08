#!/bin/bash

# AR Proactive Workflows API Setup Script
# This script checks and installs all prerequisites for the Go-based gRPC API

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Function to check if command exists
command_exists() {
    command -v "$1" >/dev/null 2>&1
}

# Function to detect OS
detect_os() {
    case "$(uname -s)" in
        Darwin*)    echo "macos";;
        Linux*)     echo "linux";;
        CYGWIN*|MINGW32*|MSYS*|MINGW*) echo "windows";;
        *)          echo "unknown";;
    esac
}

# Function to get architecture
get_arch() {
    case "$(uname -m)" in
        x86_64)  echo "amd64";;
        aarch64) echo "arm64";;
        arm64)   echo "arm64";;
        armv6l)  echo "armv6l";;
        armv7l)  echo "armv7l";;
        *)       echo "unknown";;
    esac
}

# Function to install package based on OS
install_package() {
    local package=$1
    local os=$(detect_os)
    
    case $os in
        "macos")
            if command_exists brew; then
                print_status "Installing $package using Homebrew..."
                brew install "$package"
            else
                print_error "Homebrew not found. Please install Homebrew first:"
                echo "  /bin/bash -c \"\$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)\""
                return 1
            fi
            ;;
        "linux")
            if command_exists apt-get; then
                print_status "Installing $package using apt-get..."
                sudo apt-get update && sudo apt-get install -y "$package"
            elif command_exists yum; then
                print_status "Installing $package using yum..."
                sudo yum install -y "$package"
            elif command_exists dnf; then
                print_status "Installing $package using dnf..."
                sudo dnf install -y "$package"
            elif command_exists pacman; then
                print_status "Installing $package using pacman..."
                sudo pacman -S --noconfirm "$package"
            else
                print_error "No supported package manager found. Please install $package manually."
                return 1
            fi
            ;;
        "windows")
            print_warning "Windows detected. Please install $package manually or use Chocolatey/Winget."
            return 1
            ;;
        *)
            print_error "Unsupported operating system. Please install $package manually."
            return 1
            ;;
    esac
}

# Function to check and install Go
check_go() {
    print_status "Checking Go installation..."
    
    local required_version="1.24.0"
    local min_major=1
    local min_minor=24
    
    if ! command_exists go; then
        print_warning "Go is not installed."
        print_status "Attempting to install Go $required_version..."
        install_go
        return $?
    fi
    
    local current_version=$(go version | grep -o 'go[0-9.]*' | sed 's/go//')
    local current_major=$(echo $current_version | cut -d. -f1)
    local current_minor=$(echo $current_version | cut -d. -f2)
    
    if [ "$current_major" -gt "$min_major" ] || ([ "$current_major" -eq "$min_major" ] && [ "$current_minor" -ge "$min_minor" ]); then
        print_success "Go $current_version is installed and meets requirements (>= $required_version)"
        return 0
    else
        print_warning "Go $current_version is installed but version $required_version or higher is required."
        print_status "Attempting to upgrade Go..."
        install_go
        return $?
    fi
}

# Function to install Go
install_go() {
    local os=$(detect_os)
    local arch=$(get_arch)
    local version="1.24.0"
    
    case $os in
        "macos")
            if command_exists brew; then
                print_status "Installing Go using Homebrew..."
                brew install go
            else
                print_status "Installing Go manually..."
                install_go_manually "$os" "$arch" "$version"
            fi
            ;;
        "linux")
            if command_exists snap; then
                print_status "Installing Go using snap..."
                sudo snap install go --classic
            else
                print_status "Installing Go manually..."
                install_go_manually "$os" "$arch" "$version"
            fi
            ;;
        "windows")
            print_error "Please install Go manually from https://golang.org/dl/"
            print_status "Download and run the Windows installer for Go $version"
            return 1
            ;;
        *)
            print_error "Unsupported OS for automatic Go installation"
            return 1
            ;;
    esac
}

# Function to install Go manually
install_go_manually() {
    local os=$1
    local arch=$2
    local version=$3
    local filename="go${version}.${os}-${arch}.tar.gz"
    local url="https://golang.org/dl/${filename}"
    
    print_status "Downloading Go $version for $os/$arch..."
    
    # Create temp directory
    local temp_dir=$(mktemp -d)
    cd "$temp_dir"
    
    # Download Go
    if command_exists curl; then
        curl -LO "$url"
    elif command_exists wget; then
        wget "$url"
    else
        print_error "Neither curl nor wget is available. Please install one of them or install Go manually."
        return 1
    fi
    
    # Remove existing Go installation
    if [ -d "/usr/local/go" ]; then
        print_status "Removing existing Go installation..."
        sudo rm -rf /usr/local/go
    fi
    
    # Extract and install
    print_status "Installing Go to /usr/local/go..."
    sudo tar -C /usr/local -xzf "$filename"
    
    # Add to PATH if not already there
    local shell_profile=""
    if [ -n "$BASH_VERSION" ]; then
        shell_profile="$HOME/.bashrc"
    elif [ -n "$ZSH_VERSION" ]; then
        shell_profile="$HOME/.zshrc"
    else
        shell_profile="$HOME/.profile"
    fi
    
    if ! grep -q "/usr/local/go/bin" "$shell_profile" 2>/dev/null; then
        print_status "Adding Go to PATH in $shell_profile..."
        echo 'export PATH=$PATH:/usr/local/go/bin' >> "$shell_profile"
        export PATH=$PATH:/usr/local/go/bin
    fi
    
    # Cleanup
    cd - > /dev/null
    rm -rf "$temp_dir"
    
    print_success "Go $version installed successfully"
    print_status "Please restart your terminal or run: source $shell_profile"
}

# Function to check and install Protocol Buffers compiler
check_protoc() {
    print_status "Checking Protocol Buffers compiler (protoc)..."
    
    if ! command_exists protoc; then
        print_warning "protoc is not installed. This is required for gRPC code generation."
        print_status "Attempting to install protoc..."
        install_protoc
        return $?
    else
        local version=$(protoc --version | grep -o '[0-9.]*')
        print_success "protoc $version is installed"
        return 0
    fi
}

# Function to install protoc
install_protoc() {
    local os=$(detect_os)
    
    case $os in
        "macos")
            if command_exists brew; then
                print_status "Installing protoc using Homebrew..."
                brew install protobuf
            else
                print_error "Homebrew not found. Please install protoc manually from https://grpc.io/docs/protoc-installation/"
                return 1
            fi
            ;;
        "linux")
            if install_package protobuf-compiler; then
                print_success "protoc installed successfully"
            else
                print_warning "Failed to install via package manager. Trying manual installation..."
                install_protoc_manually
            fi
            ;;
        "windows")
            print_error "Please install protoc manually from https://grpc.io/docs/protoc-installation/"
            return 1
            ;;
        *)
            print_error "Unsupported OS for automatic protoc installation"
            return 1
            ;;
    esac
}

# Function to install protoc manually
install_protoc_manually() {
    local arch=$(get_arch)
    local version="28.3"
    local os_name="linux"
    
    if [ "$(detect_os)" = "macos" ]; then
        os_name="osx"
    fi
    
    local filename="protoc-${version}-${os_name}-x86_64.zip"
    local url="https://github.com/protocolbuffers/protobuf/releases/download/v${version}/${filename}"
    
    print_status "Downloading protoc $version..."
    
    local temp_dir=$(mktemp -d)
    cd "$temp_dir"
    
    if command_exists curl; then
        curl -LO "$url"
    elif command_exists wget; then
        wget "$url"
    else
        print_error "Neither curl nor wget is available."
        return 1
    fi
    
    print_status "Installing protoc to /usr/local..."
    sudo unzip -o "$filename" -d /usr/local/
    
    cd - > /dev/null
    rm -rf "$temp_dir"
    
    print_success "protoc installed successfully"
}

# Function to check and install Air (hot reload tool)
check_air() {
    print_status "Checking Air (hot reload tool)..."
    
    if ! command_exists air; then
        print_warning "Air is not installed. This is useful for development with hot reload."
        print_status "Attempting to install Air..."
        if command_exists go; then
            go install github.com/air-verse/air@latest
            if command_exists air; then
                print_success "Air installed successfully"
            else
                print_warning "Air installation may have failed. Please ensure \$GOPATH/bin is in your PATH"
                print_status "Add this to your shell profile: export PATH=\$PATH:\$(go env GOPATH)/bin"
            fi
        else
            print_error "Go is required to install Air"
            return 1
        fi
    else
        print_success "Air is installed"
    fi
}

# Function to check MySQL client
check_mysql_client() {
    print_status "Checking MySQL client installation..."
    
    if ! command_exists mysql; then
        print_warning "MySQL client is not installed. This is needed for database operations."
        print_status "Attempting to install MySQL client..."
        local os=$(detect_os)
        case $os in
            "macos")
                install_package mysql-client || install_package mysql
                ;;
            "linux")
                install_package mysql-client || install_package default-mysql-client || install_package mysql
                ;;
            *)
                print_warning "Please install MySQL client manually for your operating system"
                return 1
                ;;
        esac
    else
        print_success "MySQL client is installed"
    fi
}

# Function to setup environment file
setup_env_file() {
    print_status "Setting up environment configuration..."
    
    if [ -f ".env" ]; then
        print_warning "Environment file .env already exists"
        print_status "Please ensure it contains the correct configuration for your setup"
    else
        print_status "Creating .env file from .env.example..."
        if [ -f ".env.example" ]; then
            cp .env.example .env
            print_success "Environment file created. Please update .env with your configuration"
            print_status "Default configuration:"
            echo "  - Database: db_arp@127.0.0.1:3306"
            echo "  - gRPC Port: 50051"
            echo "  - Server: 127.0.0.1"
        else
            print_error ".env.example file not found"
            return 1
        fi
    fi
}

# Function to install Go dependencies
install_go_dependencies() {
    print_status "Installing Go dependencies..."
    
    if [ ! -f "go.mod" ]; then
        print_error "go.mod file not found. Please run this script from the project root directory."
        return 1
    fi
    
    print_status "Running go mod download..."
    go mod download
    
    print_status "Running go mod tidy..."
    go mod tidy
    
    print_success "Go dependencies installed successfully"
}

# Function to install Go tools for gRPC
install_grpc_tools() {
    print_status "Installing gRPC Go tools..."
    
    if ! command_exists go; then
        print_error "Go is required to install gRPC tools"
        return 1
    fi
    
    print_status "Installing protoc-gen-go..."
    go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
    
    print_status "Installing protoc-gen-go-grpc..."
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
    
    # Verify installation
    if command_exists protoc-gen-go && command_exists protoc-gen-go-grpc; then
        print_success "gRPC Go tools installed successfully"
    else
        print_warning "gRPC tools may not be in PATH. Please ensure \$(go env GOPATH)/bin is in your PATH"
        local gopath=$(go env GOPATH)
        if [ -z "$gopath" ]; then
            gopath="$HOME/go"
        fi
        print_status "Add this to your shell profile: export PATH=\$PATH:$gopath/bin"
    fi
}

# Function to generate gRPC code
generate_grpc_code() {
    print_status "Generating gRPC code from proto files..."
    
    if [ ! -f "download-grpc/arp.proto" ]; then
        print_error "Proto file download-grpc/arp.proto not found"
        return 1
    fi
    
    if ! command_exists protoc; then
        print_error "protoc is required to generate gRPC code"
        return 1
    fi
    
    if ! command_exists protoc-gen-go || ! command_exists protoc-gen-go-grpc; then
        print_error "gRPC Go tools are required to generate code"
        return 1
    fi
    
    print_status "Running protoc to generate Go code..."
    protoc --go_out=. --go_opt=paths=source_relative \
           --go-grpc_out=. --go-grpc_opt=paths=source_relative \
           download-grpc/arp.proto
    
    if [ $? -eq 0 ]; then
        print_success "gRPC code generated successfully"
    else
        print_error "Failed to generate gRPC code"
        return 1
    fi
}

# Function to test the installation
test_installation() {
    print_status "Testing the installation..."
    
    if [ ! -f "go.mod" ]; then
        print_error "Not in a Go project directory"
        return 1
    fi
    
    print_status "Running go build to test compilation..."
    if go build -o tmp/main main.go; then
        print_success "Project builds successfully"
        rm -f tmp/main
    else
        print_error "Project failed to build"
        return 1
    fi
    
    print_status "Running tests..."
    if go test ./handlers/misc; then
        print_success "Tests pass successfully"
    else
        print_warning "Some tests failed, but this may be due to database configuration"
    fi
}

# Function to display next steps
show_next_steps() {
    echo
    echo "=========================================="
    echo "NEXT STEPS"
    echo "=========================================="
    echo
    print_status "1. Configure your environment:"
    echo "   - Update .env file with your database credentials"
    echo "   - Ensure MySQL database 'db_arp' exists and is accessible"
    echo
    print_status "2. Start the development server:"
    echo "   source .env && go run main.go"
    echo
    print_status "3. Or use hot reload for development:"
    echo "   source .env && air"
    echo
    print_status "4. For Docker deployment:"
    echo "   docker-compose up --build"
    echo
    print_status "5. The gRPC API will be available on:"
    echo "   127.0.0.1:50051 (or your configured GRPC_PORT)"
    echo
    print_status "6. To regenerate gRPC code after proto changes:"
    echo "   ./setup.sh --generate-grpc"
    echo
    echo "=========================================="
}

# Main execution
main() {
    echo "================================================"
    echo "AR Proactive Workflows API Setup"
    echo "================================================"
    echo
    
    local all_checks_passed=true
    local generate_grpc_only=false
    
    # Check for --generate-grpc flag
    if [ "$1" = "--generate-grpc" ]; then
        generate_grpc_only=true
    fi
    
    if [ "$generate_grpc_only" = true ]; then
        print_status "Generating gRPC code only..."
        if generate_grpc_code; then
            print_success "gRPC code generation completed"
        else
            print_error "gRPC code generation failed"
            exit 1
        fi
        exit 0
    fi
    
    # Check prerequisites
    if ! check_go; then
        all_checks_passed=false
    fi
    
    if ! check_protoc; then
        all_checks_passed=false
    fi
    
    check_mysql_client
    check_air
    
    if [ "$all_checks_passed" = false ]; then
        print_error "Some critical prerequisites failed to install."
        echo
        print_status "Please fix the issues above and run the setup script again."
        exit 1
    fi
    
    # Install dependencies and tools
    if ! install_go_dependencies; then
        print_error "Failed to install Go dependencies"
        exit 1
    fi
    
    if ! install_grpc_tools; then
        print_error "Failed to install gRPC tools"
        exit 1
    fi
    
    if ! generate_grpc_code; then
        print_error "Failed to generate gRPC code"
        exit 1
    fi
    
    setup_env_file
    
    # Test installation
    test_installation
    
    echo
    echo "================================================"
    print_success "Setup completed successfully!"
    
    show_next_steps
}

# Run main function
main "$@"