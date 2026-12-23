FROM alpine:3.21
WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

COPY server .
COPY migrations ./migrations

EXPOSE 8080
CMD ["./server"]
