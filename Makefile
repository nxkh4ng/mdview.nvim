BINARY_NAME = mdview
LOCAL_BUILD_PATH = $(HOME)/.local/share/nvim/mdview.nvim
GO_FLAGS = -trimpath -ldflags="-s -w"

dev:
	CGO_ENABLED=0 go build $(GO_FLAGS) -o $(LOCAL_BUILD_PATH)/$(BINARY_NAME) .
	ls -lha $(LOCAL_BUILD_PATH)

run:
	$(LOCAL_BUILD_PATH)/$(BINARY_NAME)
	ls -lha $(LOCAL_BUILD_PATH)

clean:
	rm -f $(LOCAL_BUILD_PATH)/$(BINARY_NAME)
	ls -lha $(LOCAL_BUILD_PATH)
