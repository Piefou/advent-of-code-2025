FROM golang:1.25
WORKKDIR /app
COPY main.go .
COPY input.txt .
RUN CGO_ENABLED=0 GOOS=linux go build -o secret-entrance

CMD ["secret-entrance"]