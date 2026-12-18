.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1796-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1796 demo
grafico:
	./bin/ara1796 grafico assets/grafico.svg
serve:
	./bin/ara1796 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1796 grafico /tmp/ara1796-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1796-grafico-check.svg
	./bin/ara1796 demo > /dev/null
	./bin/ara1796 plan exemplo/temporada.json > /dev/null
clean:
	rm -f bin/.ara1796-bin
