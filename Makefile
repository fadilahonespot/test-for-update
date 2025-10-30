.PHONY: help install run clean

help:
	@echo "🔥 Test FOR UPDATE Behavior"
	@echo ""
	@echo "Available commands:"
	@echo "  make install  - Download Go dependencies"
	@echo "  make run      - Run the test"
	@echo "  make clean    - Clean up"
	@echo ""

install:
	@echo "📦 Installing dependencies..."
	go mod download
	go mod tidy
	@echo "✅ Dependencies installed!"

run:
	@echo "🚀 Running FOR UPDATE test..."
	@echo ""
	go run main.go

clean:
	@echo "🧹 Cleaning up..."
	go clean
	@echo "✅ Clean complete!"

