.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1100-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1100 demo
grafico:
	./bin/ara1100 grafico assets/grafico.svg
serve:
	./bin/ara1100 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1100 grafico /tmp/ara1100-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1100-grafico-check.svg
	./bin/ara1100 demo > /dev/null
	./bin/ara1100 analyze exemplo/sono.json > /dev/null
clean:
	rm -f bin/.ara1100-bin
