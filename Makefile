.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara870-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara870 demo

grafico:
	./bin/ara870 grafico assets/grafico.svg

serve:
	./bin/ara870 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara870 grafico "$${TMPDIR:-/tmp}/ara870-grafico-check.svg"
	diff assets/grafico.svg "$${TMPDIR:-/tmp}/ara870-grafico-check.svg"
	./bin/ara870 demo > /dev/null
	./bin/ara870 analisar exemplo/pattern-demo.json > /dev/null
	./bin/ara870 render exemplo/pattern-demo.json "$${TMPDIR:-/tmp}/ara870-check.wav" 2 > /dev/null

clean:
	rm -f bin/.ara870-bin
