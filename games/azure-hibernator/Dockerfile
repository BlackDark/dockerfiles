FROM golang:1.27.5@sha256:3e9fdd830830e9c6005d172aefd8a14aa1fd193c9975c6cb244b7810173f6d1a

WORKDIR /app

COPY docker-install.sh .
RUN ./docker-install.sh

COPY go.mod ./

# Download all dependencies. Dependencies will be cached if the go.mod and go.sum files are not changed
RUN go mod download

COPY main.go ./

RUN go build -o main .

EXPOSE 8080

CMD ["./main"]
