FROM quay.io/pypa/manylinux_2_28_x86_64:latest

ARG GO_VERSION=1.23.12
ARG GO_SHA256=d3847fef834e9db11bf64e3fb34db9c04db14e068eeb064f49af747010454f90

RUN curl -fsSLo /tmp/go.tar.gz "https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz" \
    && echo "${GO_SHA256}  /tmp/go.tar.gz" | sha256sum --check \
    && tar -C /usr/local -xzf /tmp/go.tar.gz \
    && rm /tmp/go.tar.gz

ENV PATH="/usr/local/go/bin:/root/go/bin:${PATH}"
ENV PYTHONS="/opt/python/cp312-cp312/bin/python /opt/python/cp313-cp313/bin/python /opt/python/cp314-cp314/bin/python"

COPY requirements-manylinux.txt /tmp/requirements-manylinux.txt
RUN for PYTHON in $PYTHONS; do \
      "$PYTHON" -m pip install --no-cache-dir -r /tmp/requirements-manylinux.txt; \
    done \
    && (GOBIN=/usr/local/bin go install github.com/go-python/gopy@v0.4.10 \
        || GOPROXY=https://goproxy.cn,direct GOBIN=/usr/local/bin go install github.com/go-python/gopy@v0.4.10) \
    && (GOBIN=/usr/local/bin go install golang.org/x/tools/cmd/goimports@v0.16.0 \
        || GOPROXY=https://goproxy.cn,direct GOBIN=/usr/local/bin go install golang.org/x/tools/cmd/goimports@v0.16.0)

ENV GOPROXY=https://goproxy.cn,direct
ENV GOFLAGS=-buildvcs=false
ENV PYTHON=/opt/python/cp312-cp312/bin/python

WORKDIR /project
CMD ["/project/scripts/build-manylinux.sh"]
