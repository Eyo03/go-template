FROM golang:1.19-alpine as build

WORKDIR /app

RUN apk add alpine-sdk

COPY go.mod ./

COPY go.sum ./

RUN go mod download

RUN go mod tidy

COPY . ./

RUN GOOS=linux GOARCH=amd64  go build -tags musl -o pluk-ps-go-kafka ./cmd/service

FROM alpine

COPY --from=build /app ./app

WORKDIR /app
# ENTRYPOINT ["tail", "-f", "/dev/null"]

CMD [ "./pluk-ps-go-kafka" ]
