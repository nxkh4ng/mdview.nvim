BINARY_NAME = mdview
LOCAL_BUILD_PATH = $(HOME)/.local/share/nvim/mdview.nvim

LDFLAGS = -s -w
GO_FLAGS = -trimpath -ldflags="$(LDFLAGS)"

.PHONY: dev run clean test test-race lint fmt fmt-check fix fix-check

dev:
	CGO_ENABLED=0 go build $(GO_FLAGS) -o $(LOCAL_BUILD_PATH)/$(BINARY_NAME) .
	ls -lha $(LOCAL_BUILD_PATH)

run:
	$(LOCAL_BUILD_PATH)/$(BINARY_NAME)
	ls -lha $(LOCAL_BUILD_PATH)

clean:
	rm -f $(LOCAL_BUILD_PATH)/$(BINARY_NAME)
	ls -lha $(LOCAL_BUILD_PATH)

test:
	go test -count=1 -shuffle=on ./...

test-race:
	go test -race -count=1 -shuffle=on ./...

lint:
	go vet ./...
	golangci-lint run ./...

fix-check:
	go fix -diff ./...

fix:
	go fix ./...

fmt:
	gofmt -w .

fmt-check:
	test -z "$$(gofmt -l .)"
