#!/bin/bash

set -e

APP_NAME=devsync
VERSION=0.1.0

echo "Building DevSync..."

GOOS=linux GOARCH=amd64 go build -o build/${APP_NAME}_linux_$VERSION
GOOS=darwin GOARCH=amd64 go build -o build/${APP_NAME}_mac_$VERSION
GOOS=windows GOARCH=amd64 go build -o build/${APP_NAME}_windows_$VERSION.exe

echo "Build complete"
