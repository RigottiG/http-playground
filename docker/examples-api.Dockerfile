FROM golang:1.26-alpine

WORKDIR /app

RUN apk add --no-cache gcc musl-dev sqlite-dev

COPY go.mod ./
RUN go mod download

COPY . .

RUN go build -o api .

EXPOSE 3000

CMD ["./api"]
