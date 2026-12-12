# The fake decision model (docs/spec/fake-devices.md), built from the
# repository's root: docker build -f testenv/decision_fake/Dockerfile .
# (testenv/compose.yaml does it). Dockerfile.dockerignore beside it keeps the
# context small.
FROM golang:1.27.3 AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY testenv/decision_fake testenv/decision_fake
RUN CGO_ENABLED=0 go build -trimpath -o /out/decision-fake ./testenv/decision_fake/cmd/decision-fake

FROM gcr.io/distroless/static-debian12
COPY --from=build /out/decision-fake /decision-fake
EXPOSE 8080
ENTRYPOINT ["/decision-fake"]
