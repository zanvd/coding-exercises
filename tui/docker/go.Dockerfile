# The Go version follows the go directive in the repository's go.mod.
FROM golang:1.27

# The container runs as the host user with HOME=/tmp, so the caches must be writable there.
# GOTOOLCHAIN=local keeps go from downloading another toolchain.
ENV GOCACHE=/tmp/go-cache GOPATH=/tmp/go GOTOOLCHAIN=local

# Every container starts from the image's cache, which would otherwise be empty, so each run would spend seconds
# compiling and vetting the testing package and its dependencies. Warm it with a throwaway test and make it writable
# for any user.
RUN mkdir /tmp/warm && cd /tmp/warm \
    && printf 'module warm\n\ngo 1.27\n' > go.mod \
    && printf 'package warm\n\nimport "testing"\n\nfunc TestWarm(t *testing.T) {}\n' > warm_test.go \
    && go test . && cd / && rm -r /tmp/warm && chmod -R a+rwX /tmp/go-cache
