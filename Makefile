pack_vine_api:

	@echo "Preparando directorio de empaquetamiento para pack_vine_api"
	rm -rf /tmp/app && mkdir -p /tmp/app
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-s -w" -o /tmp/app/vine_api ./cmd/main.go

	cp ./docs/swagger.yaml  /tmp/app
	cp ./docker/Dockerfile  /tmp/app

	cp ./docs/index.html    /tmp/app
	cp ./docs/registro_cia_persona.html    /tmp/app

	@echo "Preparando directorio de empaquetamiento"
	tar -C /tmp/app . -cvzf /tmp/vine_api.tar.gz 
	rm -rf /tmp/app