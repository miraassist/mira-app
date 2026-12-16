# The fake GitHub (docs/spec/fake-devices.md), built from the repository's
# root: docker build -f testenv/github_fake/Dockerfile . (testenv/compose.yaml
# does it). Dockerfile.dockerignore beside it keeps the context small.
FROM golang:1.27.4 AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY testenv/github_fake testenv/github_fake
RUN CGO_ENABLED=0 go build -trimpath -o /out/github-fake ./testenv/github_fake/cmd/github-fake

FROM gcr.io/distroless/static-debian12
COPY --from=build /out/github-fake /github-fake
EXPOSE 8080
ENTRYPOINT ["/github-fake"]
