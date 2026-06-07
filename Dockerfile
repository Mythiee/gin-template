FROM alpine:latest

WORKDIR /app/

COPY main .

EXPOSE 9999

CMD ["./main"]