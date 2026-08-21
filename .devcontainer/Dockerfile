FROM golang:1.26.2-alpine3.23

WORKDIR /workspace

RUN apk add --no-cache \
    bash \
    git \
    ca-certificates \
    make

ARG UID=1000
RUN adduser -D -u ${UID} devuser

ENV GOBIN=/go/bin
ENV PATH="/go/bin:${PATH}"
ENV GOMODCACHE=/go/pkg/mod
ENV GOCACHE=/home/devuser/.cache/go-build

RUN mkdir -p /go/pkg/mod /go/pkg/sumdb /home/devuser/.cache/go-build
RUN chown -R devuser:devuser /go /home/devuser

USER devuser

CMD ["sleep", "infinity"]
