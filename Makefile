PYTHON ?= $(shell if [ -x .venv/bin/python ]; then echo .venv/bin/python; else echo python3; fi)
# Keep the venv path intact (its interpreter may be a symlink to a bare Python).
PYTHON_ABS := $(if $(wildcard $(PYTHON)),$(abspath $(PYTHON)),$(shell command -v python3))
PHPUNIT ?= $(if $(wildcard vendor/bin/phpunit),vendor/bin/phpunit,phpunit)
PHPUNIT_ABS := $(if $(wildcard $(PHPUNIT)),$(abspath $(PHPUNIT)),$(PHPUNIT))
VITEST ?= $(if $(wildcard node_modules/.bin/vitest),node_modules/.bin/vitest,vitest)
VITEST_ABS := $(if $(wildcard $(VITEST)),$(abspath $(VITEST)),$(VITEST))

TASK ?=
SOURCE ?=

# `LANG` is also a standard locale environment variable. Ignore the environment's value
# so the default is python, while still honouring `make test LANG=<lang>` on the
# command line.
ifeq ($(origin LANG),environment)
LANG := python
endif
LANG ?= python

ALL_TASKS := $(sort $(wildcard algorithms/*/) $(wildcard challenges/*/))
ifeq ($(TASK),)
SCOPE := $(ALL_TASKS)
else
SCOPE := $(filter %/$(TASK)/,$(ALL_TASKS))
ifeq ($(SCOPE),)
$(error no task folder matches TASK=$(TASK))
endif
endif

# Per language: STUB is the stub's file name in the recipes' shell, where $id is the task id
# and $Id the id with its first letter uppercased. TEST_PATH is what TEST_CMD gets for the
# task folder $task. TEST_CMD runs the visible tests of the paths given as arguments, in
# place, without suite/. SUITE_CMD runs the visible and suite tests in the current directory.
LANGS := python go php typescript
TEST_PATH = ./$$task
ifeq ($(LANG),python)
STUB = $$id.py
TEST_CMD = $(PYTHON) -m pytest
SUITE_CMD = $(PYTHON_ABS) -m pytest -o addopts= -p no:cacheprovider -q .
else ifeq ($(LANG),go)
STUB = $$id.go
TEST_CMD = go test
SUITE_CMD = go test -tags suite .
else ifeq ($(LANG),php)
STUB = $$Id.php
# The task folder would also collect suite/, so PHPUnit gets the visible test file.
TEST_PATH = ./$$task/$${Id}Test.php
TEST_CMD = $(PHPUNIT) -c phpunit.xml
SUITE_CMD = $(PHPUNIT_ABS) -c $(CURDIR)/phpunit.xml .
else ifeq ($(LANG),typescript)
STUB = $$id.ts
# The task folder would also collect suite/, so vitest gets the visible test file as a filter.
TEST_PATH = ./$$task/$$id.test.ts
TEST_CMD = $(VITEST) run -c vitest.config.ts
SUITE_CMD = $(VITEST_ABS) run -c $(CURDIR)/vitest.config.ts
endif

require_lang = $(if $(filter $(LANG),$(LANGS)),,$(error $@: LANG must be one of: $(LANGS)))

# Visible tests, in place, of the tasks in scope that have a stub for LANG.
.PHONY: test
test:
	$(require_lang)
	@paths=; \
	for dir in $(SCOPE); do \
		task=$${dir%/}; \
		id=$$(basename "$$task"); id=$${id%%-*}; Id=$$(printf %s "$$id" | cut -c1 | tr a-z A-Z)$${id#?}; \
		if [ -f "$$task/$(STUB)" ]; then paths="$$paths $(TEST_PATH)"; fi; \
	done; \
	if [ -z "$$paths" ]; then echo "test: no task in scope has a $(LANG) stub" >&2; exit 1; fi; \
	echo $(TEST_CMD)$$paths; \
	$(TEST_CMD)$$paths

# Visible and suite tests together, run on a copy of each task in .make-tmp/, for
# the tasks in scope that have a stub for LANG. SOURCE=solution swaps the stub for
# solutions/<stub>.
.PHONY: suite
suite:
	$(require_lang)
	@if [ -n "$(SOURCE)" ] && [ "$(SOURCE)" != "solution" ]; then \
		echo "suite: SOURCE must be empty or 'solution'" >&2; \
		exit 1; \
	fi
	@mkdir -p .make-tmp; \
	tmp=; \
	cleanup() { if [ -n "$$tmp" ]; then rm -r -- "$$tmp"; fi; rmdir .make-tmp 2>/dev/null; return 0; }; \
	trap cleanup EXIT; \
	trap 'exit 130' INT; \
	trap 'exit 143' TERM; \
	ran=; failed=; \
	for dir in $(SCOPE); do \
		task=$${dir%/}; \
		id=$$(basename "$$task"); id=$${id%%-*}; Id=$$(printf %s "$$id" | cut -c1 | tr a-z A-Z)$${id#?}; \
		stub=$(STUB); \
		if [ ! -f "$$task/$$stub" ]; then continue; fi; \
		ran=1; \
		tmp=$$(mktemp -d ".make-tmp/$$id-XXXXXX") || exit 1; \
		tar -C "$$task" --exclude=./solutions --exclude=./suite --exclude=__pycache__ -cf - . | tar -C "$$tmp" -xf - || exit 1; \
		if [ -d "$$task/suite" ]; then cp -R "$$task/suite/." "$$tmp/"; fi; \
		if [ "$(SOURCE)" = "solution" ]; then cp "$$task/solutions/$$stub" "$$tmp/$$stub"; fi; \
		if (cd "$$tmp" && $(SUITE_CMD)); then \
			echo "ok   $$task"; \
		else \
			echo "FAIL $$task" >&2; failed=1; \
		fi; \
		rm -r -- "$$tmp"; tmp=; \
	done; \
	if [ -z "$$ran" ]; then echo "suite: no task in scope has a $(LANG) stub" >&2; exit 1; fi; \
	[ -z "$$failed" ]

.PHONY: build
build:
	$(MAKE) -C tui build

.PHONY: install
install:
	sh tui/scripts/install.sh

.PHONY: docker-clean
docker-clean:
	@images=$$(docker image ls --filter 'reference=exercises-*' --format '{{.Repository}}:{{.Tag}}') || exit 1; \
	if [ -n "$$images" ]; then docker image rm $$images; else echo "no exercises images"; fi
