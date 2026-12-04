PREFIX=/usr/local

.PHONY: install

portal-uh: main.go go.mod go.sum
	go build .

install: portal-uh
	install -m 755 portal-uh $(PREFIX)/bin/portal-uh
