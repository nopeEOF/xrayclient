FROM hub.hamdocker.ir/library/alpine:latest

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY xrayclient .

ENTRYPOINT ["./xrayclient"]
