FROM --platform=$BUILDPLATFORM node:22-alpine AS frontend
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.23.9 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
ARG TARGETOS
ARG TARGETARCH
RUN case "$TARGETOS/$TARGETARCH" in linux/amd64|linux/arm64) ;; *) echo "需要 Linux AMD64 或 ARM64 目标平台" >&2; exit 1 ;; esac
ENV CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH
COPY cmd ./cmd
COPY internal ./internal

FROM build AS build-server
RUN go build -trimpath -o /server ./cmd/server

FROM build AS build-sync
RUN go build -trimpath -o /sync ./cmd/sync

FROM python:3.11-slim-bookworm AS sync
WORKDIR /app
ENV VIRTUAL_ENV=/app/.local/embedding-env \
    PIP_DISABLE_PIP_VERSION_CHECK=1 \
    PIP_NO_CACHE_DIR=1 \
    PIP_DEFAULT_TIMEOUT=120 \
    OMP_NUM_THREADS=2 \
    OPENBLAS_NUM_THREADS=1 \
    TOKENIZERS_PARALLELISM=false
RUN python -m venv "$VIRTUAL_ENV" && \
    "$VIRTUAL_ENV/bin/python" -m pip install --only-binary=:all: --no-deps \
    --index-url https://download.pytorch.org/whl/cpu "torch==2.6.0+cpu"
COPY tools/embedding/requirements.txt ./tools/embedding/
RUN "$VIRTUAL_ENV/bin/python" -m pip install --only-binary=:all: -r tools/embedding/requirements.txt && \
    "$VIRTUAL_ENV/bin/python" -m pip check
COPY tools/embedding/encode.py ./tools/embedding/
COPY --from=build-sync /sync ./sync
COPY config.yaml ./
ENTRYPOINT ["/app/sync"]
CMD ["-schedule"]

FROM scratch AS server
WORKDIR /app
COPY --from=build-server /server ./server
COPY --from=frontend /web/dist ./web/dist
COPY web/LICENSE ./web/LICENSE
COPY config.yaml ./
ENV DLSITE_ADDR=0.0.0.0:8080
EXPOSE 8080
ENTRYPOINT ["/app/server"]
