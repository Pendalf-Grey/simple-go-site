FROM golang:1.26.2-alpine AS build

WORKDIR /src

COPY go.mod .
RUN go mod download

COPY main.go .
RUN go build -o /out/go-site .

FROM alpine:3.22

WORKDIR /app

COPY --from=build /out/go-site /app/go-site

EXPOSE 8080

CMD ["/app/go-site"]
