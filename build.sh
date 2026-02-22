export GOOS=linux
export GOARCH=amd64
export CGO_ENABLED=0
export GOMODCACHE=$(pwd)/gomodcache

go build \
  -trimpath \
  -buildvcs=false \
  -ldflags "-s -w -buildid=" \
  -o kite-broadcaster
