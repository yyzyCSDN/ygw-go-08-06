# Container verification

Build with `docker build -f benzhi.Dockerfile -t ygw-go-08-06 .` and run tests
with `docker run --rm ygw-go-08-06 go test ./...`. Use
`docker run --rm -it ygw-go-08-06 bash` for an interactive model session. The
image retains Go, preloads modules, and runs offline; the build script checks
amd64 and arm64 with buildx.
