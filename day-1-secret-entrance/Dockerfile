FROM golang:1.25
WORKDIR /app
COPY input.txt .
COPY main.go .
RUN CGO_ENABLED=0 GOOS=linux go build -o secret-entrance main.go

CMD ["/app/secret-entrance"]