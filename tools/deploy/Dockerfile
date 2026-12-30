FROM alpine:3.24.4
RUN apk add --no-cache 7zip
COPY bootstrap.sh /bootstrap.sh
ENTRYPOINT ["sh", "/bootstrap.sh"]
