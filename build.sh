#!/bin/sh
# Checks that the function compiles, then packages its sources into fn.zip.
# The binary itself is built by the viax platform.
set -e
cd "$(dirname "$0")"

go mod tidy
go build -o /dev/null .
rm -f fn.zip
zip -y -q -r fn.zip . -x '.git/*' '.idea/*' '.vscode/*' '.env*' '*.DS_Store' '*.zip' 'function'
