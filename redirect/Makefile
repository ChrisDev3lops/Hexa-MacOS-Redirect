NAME := libEvoraRedirect.dylib
ARCHS := -arch x86_64 -arch arm64
MIN_MACOS := -mmacosx-version-min=10.13
SDK ?= $(shell xcrun --sdk macosx --show-sdk-path)
CFLAGS := -isysroot $(SDK) -fobjc-arc -O2 -Wall -Wextra $(ARCHS) $(MIN_MACOS)
LDFLAGS := -isysroot $(SDK) -dynamiclib -framework Foundation -lcurl $(ARCHS) $(MIN_MACOS)

all: $(NAME)

$(NAME): EvoraRedirect.m
	clang $(CFLAGS) $(LDFLAGS) -o $@ $<
	codesign --force --sign - $@

clean:
	rm -f $(NAME)

.PHONY: all clean
