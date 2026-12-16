.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara100-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara100 demo

grafico:
	./bin/ara100 grafico assets/grafico.svg

serve:
	./bin/ara100 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara100 grafico /tmp/ara100-grafico-check.svg
	diff assets/grafico.svg /tmp/ara100-grafico-check.svg
	./bin/ara100 demo > /dev/null
	./bin/ara100 avaliar exemplo/expressao.json > /dev/null

clean:
	rm -f bin/.ara100-bin
