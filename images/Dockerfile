FROM --platform=$BUILDPLATFORM golang:1.27.3-alpine AS builder

ARG TARGETOS
ARG TARGETARCH
ENV GOOS=$TARGETOS
ENV GOARCH=$TARGETARCH
ENV HTTP_PROXY=$http_proxy
ENV HTTPS_PROXY=$https_proxy

WORKDIR /usr/src/sriov-network-device-plugin
COPY . .

RUN apk add --no-cache --virtual build-dependencies build-base hwdata-pci
# The runtime image has no musl loader, so build static binaries.
RUN make clean && make build STATIC=1

FROM alpine:3 AS ddp-builder

ENV HTTP_PROXY=$http_proxy
ENV HTTPS_PROXY=$https_proxy

ADD images/ddptool-1.0.1.12.tar.gz /tmp/ddptool/
RUN apk add --no-cache --virtual build-dependencies build-base linux-headers

WORKDIR /tmp/ddptool
# The runtime image has no musl loader, so link ddptool statically too.
RUN make CC="gcc -static -std=gnu17 -Wno-error=address"

# The runtime image has no shell or package manager: copy in the PCI ID
# database and run sriovdp directly instead of images/entrypoint.sh.
FROM nvcr.io/nvidia/distroless/go:v4.1.8
COPY --from=builder /usr/share/hwdata /usr/share/hwdata
COPY --from=builder /usr/src/sriov-network-device-plugin/build/sriovdp /usr/bin/
COPY --from=builder /usr/src/sriov-network-device-plugin/build/sriovdpchecker /usr/bin/
COPY --from=ddp-builder /tmp/ddptool/ddptool /usr/bin/

WORKDIR /
LABEL io.k8s.display-name="SRIOV Network Device Plugin"
ENTRYPOINT ["/usr/bin/sriovdp"]
CMD ["-v", "10", "-logtostderr"]
# Define the health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
  CMD ["/usr/bin/sriovdpchecker"]
