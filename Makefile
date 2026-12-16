.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara772-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara772 demo

grafico:
	./bin/ara772 grafico assets/grafico.svg

serve:
	./bin/ara772 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara772 grafico /tmp/ara772-grafico-check.svg
	diff assets/grafico.svg /tmp/ara772-grafico-check.svg
	./bin/ara772 demo > /dev/null

clean:
	rm -f bin/.ara772-bin
