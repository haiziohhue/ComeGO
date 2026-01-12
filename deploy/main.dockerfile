FROM ubuntu:latest
# 证书
RUN apt-get update && apt-get install -y ca-certificates \
 tzdata
ENV TZ=Asia/Shanghai
COPY build/api /app/api
WORKDIR /app
RUN mkdir -p /app/out
RUN chmod 755 /app/api
ENTRYPOINT [ "/app/api" ]