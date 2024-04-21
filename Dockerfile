FROM golang:1.22.2 as builder

LABEL maintainer="espewo@stud.ntnu.no"
LABEL stage=builder

RUN apt-get update && apt-get install -y \
	curl \
	net-tools 

WORKDIR /go/src/app

COPY . /go/src/app
COPY ./internal/handler /go/src/app/internal/handler
COPY ./internal/model /go/src/app/internal/model
COPY ./pkg/cache /go/src/app/pkg/cache
COPY ./pkg/customhttp /go/src/app/pkg/customhttp
COPY ./pkg/customjson /go/src/app/pkg/customjson
COPY ./pkg/db /go/src/app/pkg/db
COPY ./cmd /go/src/app/cmd

RUN CGO_ENABLED=0 GOOS=linux go build -a -ldflags '-extldflags "-static"' -o app ./cmd/

EXPOSE 8080

ENTRYPOINT ["./app"]
