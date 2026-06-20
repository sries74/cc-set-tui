BINARY := cc-set-tui

.PHONY: build install clean test

build:
	go build -o $(BINARY) .

install: build
	mkdir -p ~/bin
	cp $(BINARY) ~/bin/
	chmod +x ~/bin/$(BINARY)
	@echo "Installed to ~/bin/$(BINARY). Make sure ~/bin is in your PATH."

clean:
	rm -f $(BINARY)

test:
	go test ./...
