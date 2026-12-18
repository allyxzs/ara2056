.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara2056-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara2056 demo
grafico:
	./bin/ara2056 grafico assets/grafico.svg
serve:
	./bin/ara2056 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara2056 grafico /tmp/ara2056-grafico-check.svg
	diff assets/grafico.svg /tmp/ara2056-grafico-check.svg
	./bin/ara2056 demo > /dev/null
	./bin/ara2056 plan exemplo/items.json > /dev/null
clean:
	rm -f bin/.ara2056-bin
