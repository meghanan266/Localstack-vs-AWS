.PHONY: all build-api build-loadtest build-benchmark build-setup clean run-local run-aws test-local test-aws

# Build all binaries
all: build-api build-loadtest build-benchmark build-setup

# Build API server
build-api:
	@echo "Building API server..."
	go build -o bin/weather-api.exe ./cmd/api

# Build load test tool
build-loadtest:
	@echo "Building load test tool..."
	go build -o bin/loadtest.exe ./cmd/loadtest

# Build benchmark tool
build-benchmark:
	@echo "Building benchmark tool..."
	go build -o bin/benchmark.exe ./cmd/benchmark

# Build setup tool
build-setup:
	@echo "Building setup tool..."
	go build -o bin/setup.exe ./cmd/setup

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -rf bin/
	mkdir bin

# Run API in local environment
run-local: build-api
	@echo "Starting API in local environment..."
	set ENVIRONMENT=local && bin/weather-api.exe

# Run API in AWS environment
run-aws: build-api
	@echo "Starting API in AWS environment..."
	set ENVIRONMENT=aws && bin/weather-api.exe

# Run load test
test-local: build-loadtest
	bin/loadtest.exe -requests 100

# Run benchmark
benchmark-local: build-benchmark
	bin/benchmark.exe -env local -iterations 5 -requests 100

benchmark-aws: build-benchmark
	bin/benchmark.exe -env aws -iterations 5 -requests 100