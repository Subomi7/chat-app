FROM golang:1.24.5 AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o server ./main.go

FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=build /app/server .
ENV PORT=3000
EXPOSE 3000
CMD ["./server"]