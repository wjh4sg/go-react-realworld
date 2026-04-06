FROM golang:1.25.1-alpine

WORKDIR /app/apps/api-go

COPY apps/api-go/go.mod apps/api-go/go.sum ./
RUN go mod download

COPY apps/api-go ./

EXPOSE 3000

CMD ["go", "run", "./cmd/api"]
