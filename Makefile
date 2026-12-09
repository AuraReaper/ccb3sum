BIN ?= ./bin/ccb3sum
VECTORS ?= test_vectors.json
LEN ?= 0

.PHONY: build verify verify-all clean

build:
	go build -o $(BIN) ./cmd

# Usage: make verify LEN=0m
verify: build
	@./make_input $(LEN) > bin/input_$(LEN).bin
	@ACTUAL=$$($(BIN) bin/input_$(LEN).bin | awk '{print $$1}'); \
	python3 -c 'import json, sys; \
	len_val = int(sys.argv[1]); \
	actual = sys.argv[2]; \
	data = json.load(open(sys.argv[3])); \
	case = next((c for c in data["cases"] if c["input_len"] == len_val), None); \
	assert case is not None, f"input_len {len_val} not found in {sys.argv[3]}"; \
	expected = case["hash"][:len(actual)]; \
	print(f"Length:   {len_val}"); \
	print(f"Actual:   {actual}"); \
	print(f"Expected: {expected}"); \
	print(f"Match:    {str(actual == expected).lower()}")' $(LEN) "$$ACTUAL" $(VECTORS)

# Runs every input_len in test_vectors.json automatically
verify-all: build
	@python3 ./verify_all.py $(VECTORS) $(BIN)

clean:
	rm -f input_*.bin $(BIN)
