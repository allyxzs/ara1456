.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1456-bin .
test:
	go vet ./...
	go test ./... -count=1 -v
demo:
	./bin/ara1456 demo
grafico:
	./bin/ara1456 grafico assets/grafico.svg
serve:
	./bin/ara1456 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1456 grafico /tmp/ara1456-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1456-grafico-check.svg
	./bin/ara1456 demo > /dev/null
	./bin/ara1456 explore exemplo/escalas.json > /dev/null
clean:
	rm -f bin/.ara1456-bin
