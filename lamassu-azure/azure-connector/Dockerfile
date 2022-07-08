FROM golang:1.16 AS build
WORKDIR /usr/src/app
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY . .
ENV GOSUMDB=off
RUN CGO_ENABLED=0 go build -mod=vendor -o azure-connector cmd/main.go

FROM alpine:3.14
COPY --from=build /usr/src/app/azure-connector /
CMD ["/azure-connector"]
