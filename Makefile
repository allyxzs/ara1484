.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1484-bin .
test:
	go test ./...
demo: build
	./bin/ara1484 demo
grafico: build
	./bin/ara1484 grafico assets/grafico.svg
serve: build
	./bin/ara1484 serve
assets:
	python3 tools/make_assets.py
check: test build
	./bin/ara1484 grafico /tmp/ara1484-grafico.svg
	diff assets/grafico.svg /tmp/ara1484-grafico.svg
	./bin/ara1484 demo > /dev/null
	./bin/ara1484 filter exemplo/filtro.json > /dev/null
	@echo CHECK OK
clean:
	rm -f bin/.ara1484-bin
