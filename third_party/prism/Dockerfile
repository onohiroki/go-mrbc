# Builds prism.wasm from ruby/prism at the pinned commit.
#
# Usage (from the repository root):
#   docker build -f third_party/prism/Dockerfile \
#     --output type=local,dest=/tmp/prism-wasm third_party/prism
#   cp /tmp/prism-wasm/prism.wasm third_party/prism/prism.wasm
FROM ruby:3.4-slim-bookworm AS build

ARG WASI_SDK_VERSION=25
ARG WASI_SDK_RELEASE=25.0
ARG PRISM_COMMIT=c0e37816e97e23e92524a4070e1b99a4025bc63f

RUN apt-get update \
    && apt-get install -y --no-install-recommends \
        build-essential curl make ca-certificates \
        libyaml-dev pkg-config \
    && rm -rf /var/lib/apt/lists/*

ARG TARGETARCH
RUN case "${TARGETARCH}" in \
        amd64) WASI_ARCH=x86_64 ;; \
        arm64) WASI_ARCH=arm64 ;; \
        *) echo "unsupported architecture: ${TARGETARCH}" >&2; exit 1 ;; \
    esac \
    && curl -fsSL -o /tmp/wasi-sdk.tar.gz \
        "https://github.com/WebAssembly/wasi-sdk/releases/download/wasi-sdk-${WASI_SDK_VERSION}/wasi-sdk-${WASI_SDK_RELEASE}-${WASI_ARCH}-linux.tar.gz" \
    && mkdir -p /opt/wasi-sdk \
    && tar xzf /tmp/wasi-sdk.tar.gz -C /opt/wasi-sdk --strip-components=1 \
    && rm /tmp/wasi-sdk.tar.gz

WORKDIR /prism
RUN curl -fsSL "https://github.com/ruby/prism/archive/${PRISM_COMMIT}.tar.gz" | tar -xz --strip-components=1
RUN bundle install
RUN bundle exec rake templates \
    && make wasm WASI_SDK_PATH=/opt/wasi-sdk

FROM scratch
COPY --from=build /prism/javascript/src/prism.wasm /prism.wasm
