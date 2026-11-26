# Builds one of the mock services. Usage:
#   docker build --build-arg CMD=mockguardrail -t mockguardrail .
FROM golang:1.25-alpine AS build
ARG CMD
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
RUN CGO_ENABLED=0 go build -trimpath -o /out/app ./cmd/${CMD}

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/app /app
ENTRYPOINT ["/app"]
