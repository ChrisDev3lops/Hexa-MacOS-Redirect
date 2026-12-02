#!/bin/sh
cd "$(dirname "$0")"
go build -o evora . && ./evora
