BCI_GO_TAG ?= 1.26
CLI_VERSION ?= $(COMMIT_SHA)
COMMIT_SHA := $(shell git describe --always --dirty --exclude='*')
ETCD_VERSION ?= v3.7.3
IPERF3_VERSION ?= 3.22
NETPERF_VERSION ?= afc51ff9764741da4ed6702651fba9d9c23f8557

# use BCL golang image to compile the CLI and run unit test
DOCKER ?= docker

IMAGE_PLATFORMS ?= linux/amd64
DIST_DIR := dist

go/build:
	$(DOCKER) build --rm --pull \
		--platform $(IMAGE_PLATFORMS) \
		--build-arg BCI_GO_TAG=$(BCI_GO_TAG) \
		--build-arg CLI_VERSION=$(CLI_VERSION) \
		--output=type=local,dest=$(DIST_DIR) \
		--target=hvperf-dist \
		.

go/test:
	$(DOCKER) build --rm --pull \
		--platform $(IMAGE_PLATFORMS) \
		--build-arg BCI_GO_TAG=$(BCI_GO_TAG) \
		--output=type=cacheonly \
		--target=hvperf-test \
		.

go/lint:
	$(DOCKER) build --rm --pull \
		--platform $(IMAGE_PLATFORMS) \
		--build-arg BCI_GO_TAG=$(BCI_GO_TAG) \
		--output=type=cacheonly \
		--target=hvperf-lint \
		.

dist/tools:
	$(DOCKER) build --rm --pull \
		--platform $(IMAGE_PLATFORMS) \
		--build-arg BCI_GO_TAG=$(BCI_GO_TAG) \
		--build-arg CLI_VERSION=$(CLI_VERSION) \
		--build-arg ETCD_VERSION=$(ETCD_VERSION) \
		--build-arg IPERF3_VERSION=$(IPERF3_VERSION) \
		--build-arg NETPERF_VERSION=$(NETPERF_VERSION) \
		--output=type=local,dest=$(DIST_DIR) \
		--target=tools-dist \
		.

codegen:
	rm -rf ./internal/suites/$(PACKAGE_NAME)
	mkdir -p ./internal/suites/$(PACKAGE_NAME)
	touch ./internal/suites/$(PACKAGE_NAME)/$(SUITE_NAME).go
	go run ./cmd/codegen/main.go -suite $(SUITE_NAME) -package $(PACKAGE_NAME) -description "$(DESCRIPTION)" > ./internal/suites/$(PACKAGE_NAME)/$(SUITE_NAME).go
	echo "package ${PACKAGE_NAME}" > ./internal/suites/$(PACKAGE_NAME)/doc.go
	touch ./internal/suites/$(PACKAGE_NAME)/doc.go
	go fmt -x ./internal/suites/$(PACKAGE_NAME)/...
	goimports -e -l -w ./internal/suites/$(PACKAGE_NAME)

dist/skills:
	rm -rf $(DIST_DIR)/skills
	mkdir -p $(DIST_DIR)
	cp -R ./skills $(DIST_DIR)/

dist/clean:
	rm -rf $(DIST_DIR)

release: dist/clean go/build dist/tools dist/skills
	cp README.md LICENSE $(DIST_DIR)
	chmod 755 $(DIST_DIR)
	REL_DIR=$(DIST_DIR)-$(CLI_VERSION) && \
	rm -rf $${REL_DIR} && \
	mkdir $${REL_DIR} && \
	tar --exclude="__pycache__" \
		--transform 's,^\.,hvperf-$(CLI_VERSION),S' \
		-czf $${REL_DIR}/hvperf-$(CLI_VERSION).tar.gz -C $(DIST_DIR) .

.PHONY: go/build go/test go/lint dist/clean dist/tools dist/skills release

.NOTPARALLEL: release
