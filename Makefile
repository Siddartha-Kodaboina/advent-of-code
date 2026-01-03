# Advent of Code - Makefile
# Usage: make <command> year=YYYY day=DD [part=N]

SHELL := /bin/bash
.PHONY: help new run test fetch submit clean build

# Default year to current year
year ?= $(shell date +%Y)
# Day must be provided for most commands
day ?= 0
# Part (1, 2, or 0 for both)
part ?= 0

# Padded day (e.g., 01, 02, ..., 25)
DAY_PAD := $(shell printf "%02d" $(day))
DAY_DIR := $(year)/day$(DAY_PAD)

help: ## Show this help
	@echo "Advent of Code - Go Solutions"
	@echo ""
	@echo "Usage: make <command> year=YYYY day=DD [part=N]"
	@echo ""
	@echo "Commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'
	@echo ""
	@echo "Examples:"
	@echo "  make new year=2025 day=1      Create scaffolding for Day 1"
	@echo "  make fetch year=2025 day=1    Download input for Day 1"
	@echo "  make run year=2025 day=1      Run both parts"
	@echo "  make run year=2025 day=1 part=1  Run only Part 1"
	@echo "  make test year=2025 day=1     Run tests for Day 1"
	@echo "  make submit year=2025 day=1 part=1  Submit Part 1 answer"
	@echo "  DEBUG=1 make run year=2025 day=1    Run with debug output"

new: ## Create new day from template (year=YYYY day=DD)
	@if [ "$(day)" = "0" ]; then echo "Error: day is required"; exit 1; fi
	@if [ -d "$(DAY_DIR)" ]; then echo "Error: $(DAY_DIR) already exists"; exit 1; fi
	@echo "Creating $(DAY_DIR)..."
	@mkdir -p $(DAY_DIR)
	@sed 's/dayXX/day$(DAY_PAD)/g; s/YEAR/$(year)/g; s/DAY/$(day)/g' templates/solution.go.tmpl > $(DAY_DIR)/solution.go
	@sed 's/dayXX/day$(DAY_PAD)/g; s/YEAR/$(year)/g; s/DAY/$(day)/g' templates/solution_test.go.tmpl > $(DAY_DIR)/solution_test.go
	@touch $(DAY_DIR)/example.txt
	@echo "Created $(DAY_DIR)/"
	@echo "  - solution.go      (write your solution here)"
	@echo "  - solution_test.go (tests)"
	@echo "  - example.txt      (paste example input here)"
	@echo ""
	@echo "Next steps:"
	@echo "  1. make fetch year=$(year) day=$(day)"
	@echo "  2. Paste example from problem into $(DAY_DIR)/example.txt"
	@echo "  3. Edit $(DAY_DIR)/solution.go"

run: ## Run solution (year=YYYY day=DD [part=N])
	@if [ "$(day)" = "0" ]; then echo "Error: day is required"; exit 1; fi
	@if [ ! -d "$(DAY_DIR)" ]; then echo "Error: $(DAY_DIR) does not exist. Run 'make new' first."; exit 1; fi
	@cd $(DAY_DIR) && go run . -part=$(part)

test: ## Run tests (year=YYYY day=DD)
	@if [ "$(day)" = "0" ]; then echo "Error: day is required"; exit 1; fi
	@if [ ! -d "$(DAY_DIR)" ]; then echo "Error: $(DAY_DIR) does not exist"; exit 1; fi
	@echo "Testing $(DAY_DIR)..."
	@cd $(DAY_DIR) && go test -v

test-all: ## Run all tests
	@go test ./...

fetch: ## Download input from AOC (year=YYYY day=DD)
	@if [ "$(day)" = "0" ]; then echo "Error: day is required"; exit 1; fi
	@echo "Fetching input for $(year) Day $(day)..."
	@mkdir -p $(DAY_DIR)
	@go run cmd/aoc/main.go -year=$(year) -day=$(day) -fetch
	@echo "Input saved to $(DAY_DIR)/input.txt"

submit: ## Submit answer (year=YYYY day=DD part=N)
	@if [ "$(day)" = "0" ]; then echo "Error: day is required"; exit 1; fi
	@if [ "$(part)" = "0" ]; then echo "Error: part is required (1 or 2)"; exit 1; fi
	@echo "Submitting answer for $(year) Day $(day) Part $(part)..."
	@go run cmd/aoc/main.go -year=$(year) -day=$(day) -part=$(part) -submit

build: ## Build the CLI tool
	@go build -o aoc ./cmd/aoc

clean: ## Clean build artifacts
	@rm -f aoc
	@go clean

lint: ## Run linter
	@golangci-lint run ./...

fmt: ## Format code
	@go fmt ./...

# Debug run
debug: ## Run with debug output (year=YYYY day=DD [part=N])
	@DEBUG=1 $(MAKE) run year=$(year) day=$(day) part=$(part)

# Quick shortcuts (requires day to be set)
d1: day=1
d1: run
d2: day=2
d2: run
d3: day=3
d3: run
d4: day=4
d4: run
d5: day=5
d5: run
