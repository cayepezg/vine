FROM alpine:3.25.1

LABEL version="1.0"
LABEL description="API integracion VINE"
LABEL vendor="Carlos Yépez. cayepezg@gmail.com"

RUN apk update && \
    apk add --no-cache tzdata

ENV API_SERVER_PORT=8080
ENV TZ=America/Caracas

COPY ./vine_api         /app/
COPY ./swagger.yaml     /app/swagger.yaml

COPY ./index.html                       /app/index.html
COPY ./registro_cia_persona.html        /app/registro_cia_persona.html

EXPOSE 8080
WORKDIR /app
ENTRYPOINT ["/app/vine_api"]
