.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1304-bin .
test:
	go vet ./...
	go test ./... -count=1 -v
demo:
	./bin/ara1304 demo
grafico:
	./bin/ara1304 grafico assets/grafico.svg
serve:
	./bin/ara1304 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1304 grafico /tmp/ara1304-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1304-grafico-check.svg
	./bin/ara1304 demo > /dev/null
	./bin/ara1304 design exemplo/projeto.json > /dev/null
clean:
	rm -f bin/.ara1304-bin
