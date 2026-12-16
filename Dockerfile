FROM golang:1.27.1
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN go build -o server .
EXPOSE 8000
CMD ["./server"]