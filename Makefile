.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara620-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara620 demo

grafico:
	./bin/ara620 grafico assets/grafico.svg

serve:
	./bin/ara620 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara620 grafico /tmp/ara620-grafico-check.svg
	diff assets/grafico.svg /tmp/ara620-grafico-check.svg
	./bin/ara620 demo > /dev/null

clean:
	rm -f bin/.ara620-bin
