FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY apps/api apps/api
COPY apps/worker apps/worker
COPY datasets datasets
COPY migrations migrations
COPY internal internal
RUN mkdir -p /out && CGO_ENABLED=0 go build -trimpath -o /out/ ./apps/api ./apps/worker && go clean -cache
FROM alpine:3.23
RUN apk add --no-cache ca-certificates tzdata
COPY --from=build /out/ /app/
USER 65532:65532
