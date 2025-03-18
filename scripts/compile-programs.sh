#!/bin/bash
set -e

go build -o bin/app cmd/app/main.go
go build -o bin/tools cmd/tools/main.go
