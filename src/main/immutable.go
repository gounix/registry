/*
MIT License

Copyright (c) 2026-2027 gounix

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
*/

package main

import (
        "log/slog"
	"regexp"
	"strings"
)

func isImmutable(image string, tag string) bool {
	slog.Info("isImmutable", "image", image, "tag", tag)
	list := strings.Split(Env.ImmutableImagesRegex,",")

	// loop over the regular expressions in the blacklist to see if image is present
	found := false
        for _, pattern := range list {
                matched, err := regexp.Match(pattern, []byte(image))
                if err != nil {
                        slog.Info("isImmutable", "image", image, "err", err)
                        continue
                }
                if matched {
                        slog.Info("isImmutable", "image", image, "pattern", pattern, "return", true)
			found = true
                        break
                }
        }
	if ! found {
		slog.Info("isImmutable false, name not on list")
		return false
	}

	// check to see if it is already in the catalog
	_, err := tagToDigestFromDb(image, tag)
	if err != nil {
		// not found, so we can write it, immutable = false
		slog.Info("isImmutable false, not yet in db")
		return false
	}

	slog.Info("isImmutable true")
	return true
}

