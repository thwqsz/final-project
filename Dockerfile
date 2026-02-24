FROM golang:1.24 

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN go build -o todo ./main.go

ENV TODO_PORT=7540
ENV TODO_DBFILE=/data/scheduler.db
ENV TODO_PASSWORD=12345

VOLUME ["/data"]

EXPOSE 7540

CMD ["/app/todo"]