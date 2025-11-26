#!/bin/bash
set -e

go build -o bin/app cmd/app/main.go
go build -o bin/tools cmd/tools/main.go

# -s — убирает символы отладки.
# -w — убирает информацию о таблице символов.
#go build -ldflags "-s -w" -o bin/app_opt cmd/app/main.go
#go build -ldflags "-s -w" -o bin/tools_opt cmd/tools/main.go

# Максимальное сжатие
# sudo apt update && sudo apt install upx-ucl -y
# upx --best --lzma bin/app -o bin/app_max_comp
# upx --best --lzma bin/tools -o bin/tools_max_comp
