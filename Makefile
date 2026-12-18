.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1504-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1504 demo
grafico:
	./bin/ara1504 grafico assets/grafico.svg
serve:
	./bin/ara1504 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1504 grafico /tmp/ara1504-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1504-grafico-check.svg
	./bin/ara1504 demo > /dev/null
	./bin/ara1504 notebook exemplo/aluguel.json > /dev/null
clean:
	rm -f bin/.ara1504-bin
