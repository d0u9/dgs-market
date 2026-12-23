# The page and the Go build run on the building machine; only the binary is made
# for the target.
FROM --platform=$BUILDPLATFORM node:26.15.1-bookworm-slim@sha256:91800df00693b328158b9ed5ed77eb28d63afdba500fed37789eed57dc17e214 AS web
WORKDIR /src/web
# keepsync is installed from its public repository, by commit.
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates git && \
    git config --global url."https://github.com/".insteadOf "ssh://git@github.com/"
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY . /src
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.27.5-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist web/dist
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -o /dgs-market ./cmd/dgs-market

# It runs as a user without privileges, and has the time zones the model needs.
FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=build /dgs-market /dgs-market
EXPOSE 8080
ENTRYPOINT ["/dgs-market"]
CMD ["-config", "/etc/dgs-market/config.yaml"]
