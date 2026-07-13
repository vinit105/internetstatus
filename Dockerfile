FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/internetstatus ./cmd/server

FROM gcr.io/distroless/static:nonroot
COPY --from=build /out/internetstatus /internetstatus
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/internetstatus"]
