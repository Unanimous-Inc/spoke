TANDEM ?= tandem

all: bin/spoke

bin/spoke: src/main.tdm src/grep.tdm src/pattern.tdm
	@mkdir -p bin
	$(TANDEM) build src/main.tdm -o bin/spoke

test: bin/spoke
	@fail=0; for t in tests/*.tdm; do \
		if ! $(TANDEM) run "$$t"; then echo "FAIL $$t"; fail=1; fi; \
	done; exit $$fail

clean:
	rm -rf bin
.PHONY: all test clean
