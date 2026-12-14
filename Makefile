.PHONY: test demo grafico serve

test:
	go test ./...

demo:
	./bin/ara443 demo

grafico:
	./bin/ara443 grafico

serve:
	./bin/ara443 serve
