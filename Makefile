# C++ Hex Converter Makefile

.PHONY: build clean test help

# Default target
all: build

# Build the executable
build:
	@echo "Building C++ Hex Converter..."
	go build -o cpphexconv main.go
	@echo "Build complete!"

# Build for Windows
build-windows:
	@echo "Building for Windows..."
	GOOS=windows GOARCH=amd64 go build -o cpphexconv.exe main.go
	@echo "Windows build complete!"

# Build for Linux
build-linux:
	@echo "Building for Linux..."
	GOOS=linux GOARCH=amd64 go build -o cpphexconv main.go
	@echo "Linux build complete!"

# Build for macOS
build-macos:
	@echo "Building for macOS..."
	GOOS=darwin GOARCH=amd64 go build -o cpphexconv main.go
	@echo "macOS build complete!"

# Build for all platforms
build-all: build-windows build-linux build-macos
	@echo "All platform builds complete!"

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -f cpphexconv cpphexconv.exe test.txt test_output.h
	@echo "Clean complete!"

# Run tests
test: build
	@echo "Running tests..."
	@echo "Creating test file..."
	echo "Hello World! This is a test file for hex conversion." > test.txt
	@echo "Converting test.txt to hex:"
	./cpphexconv test.txt
	@echo "Converting with custom settings:"
	./cpphexconv -o test_output.h -var my_test_data -bytes 8 test.txt
	@echo "Generated header file:"
	@cat test_output.h
	@echo "Tests complete!"

# Show help
help:
	@echo "C++ Hex Converter Makefile"
	@echo ""
	@echo "Available targets:"
	@echo "  build        - Build for current platform"
	@echo "  build-windows- Build for Windows"
	@echo "  build-linux  - Build for Linux"
	@echo "  build-macos  - Build for macOS"
	@echo "  build-all    - Build for all platforms"
	@echo "  clean        - Remove build artifacts"
	@echo "  test         - Run tests"
	@echo "  help         - Show this help"
	@echo ""
	@echo "Usage examples:"
	@echo "  make build"
	@echo "  make test"
	@echo "  ./cpphexconv image.png"
	@echo "  ./cpphexconv -o resources.h font.ttf image.png"
