#!/bin/sh
# Buduje DebloatProConnector.exe (Windows x64) i paczkę ZIP. Wymaga Go 1.22+.
set -e
cd "$(dirname "$0")"
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o dist/DebloatProConnector/DebloatProConnector.exe .
echo "Gotowe: connector/dist/DebloatProConnector/DebloatProConnector.exe"
cp CZYTAJ.txt dist/DebloatProConnector/CZYTAJ.txt
(
  cd dist
  rm -f ../DebloatProConnector.zip
  zip -q -X -r ../DebloatProConnector.zip DebloatProConnector
)
