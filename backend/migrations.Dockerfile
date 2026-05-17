FROM 233110571875.dkr.ecr.us-west-1.amazonaws.com/postgres-base:16-alpine

WORKDIR /migrations

COPY ./certs/us-west-1-bundle.pem /migrations/us-west-1-bundle.pem

COPY ./db/migrations /migrations

# Override entrypoint to ensure we always run shell commands, not postgres
ENTRYPOINT ["sh", "-c"]

CMD ["psql --help"]
