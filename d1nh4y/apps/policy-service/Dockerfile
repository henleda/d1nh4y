FROM golang:1.24

WORKDIR /workspace

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN apt-get update && apt-get install -y --no-install-recommends build-essential && rm -rf /var/lib/apt/lists/* \
	&& CGO_ENABLED=1 GOOS=linux go build -o /usr/local/bin/policy-service ./cmd/server

ENV POLICY_SERVICE_ADDR=:8080
ENV POLICY_SIMULATOR_URL=http://simulator:9000

EXPOSE 8080

CMD ["/usr/local/bin/policy-service"]

