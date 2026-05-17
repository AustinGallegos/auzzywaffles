# ---- Builder ----
FROM public.ecr.aws/docker/library/golang:1.24.1 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o server .

FROM public.ecr.aws/docker/library/alpine:3.19

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/server .

COPY --from=builder /app/certs ./certs

RUN adduser -D appuser
USER appuser

LABEL org.opencontainers.image.title="auzzywaffles-backend" \
      org.opencontainers.image.version="0.0.0"

EXPOSE 8080
CMD ["./server"]
      