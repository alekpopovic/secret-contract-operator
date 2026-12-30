#!/usr/bin/env bash
set -euo pipefail
mkdir -p bin
go test ./internal/contract -run '^$' -bench BenchmarkContracts -benchmem \
  -cpuprofile bin/cpu.out -memprofile bin/memory.out -o bin/validation.test
go tool pprof -top -nodecount=10 bin/cpu.out
go tool pprof -top -nodecount=10 bin/memory.out
