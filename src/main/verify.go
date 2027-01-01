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
	"encoding/json"
	"fmt"
	"github.com/gounix/goregistry/v2"
	"log/slog"
	"regexp"
	"strings"
	"time"
)

func verifyBlob(img string, digest string) (bool, error) {
	// return false on fatal error so the image will be removed
	ok, err := verifyDigestDb(img, digest)
	if err != nil {
		slog.Error("verifyBlob", "img", img, "digest", digest, "err", err)
		return ok, err
	}
	if ! ok {
		str := fmt.Sprintf("FATAL image: %s digest does not match", img)
		insertVerifyMessage(str)
	}
	slog.Info("verifyBlob", "img", img, "digest", digest, "ok", ok)
	return ok, err
}

func verifyManifest(img string, digest string, descr string) bool {
	var man goregistry.JsonManifestT

	slog.Info("verifyManifest", "digest", digest, "descr", descr)
	manifest, err := manifestFromDb(img, digest)
        if err != nil {
                slog.Error("verifyManifest manifestFromDb", "err", err)
                // a temporary error, like a db server with problems
		str := fmt.Sprintf("WARNING image: %s cannot read manifest %s %s", img, digest, descr)
		insertVerifyMessage(str)
                return true
        }
	if manifest.Digest == "" {
		str := fmt.Sprintf("FATAL image: %s empty manifest %s", img, digest)
		insertVerifyMessage(str)
		return false
	}
	err = json.Unmarshal(manifest.Data, &man)
	if err != nil {
		slog.Info("verifyManifest unmarshal", "err", err)
		// manifestlist garbled
		str := fmt.Sprintf("FATAL image: %s cannot parse manifest %s", img, digest)
		insertVerifyMessage(str)
		return false
	}

	ok, _ := verifyBlob(img, digest)
	slog.Info("verifyManifest verify digest", "digest", digest, "ok", ok)

	for _, layer := range man.Layers {
		slog.Info("layer", "used", layer.Digest)
		subOk, _ := verifyBlob(img, layer.Digest)
		slog.Info("verifyManifest verify layer", "digest", layer.Digest, "ok", subOk)
		ok = ok && subOk
	}

	subOk, _ := verifyBlob(img, man.Config.Digest)
	slog.Info("verifyManifest verify config", "digest", man.Config.Digest, "ok", subOk)
	ok = ok && subOk

	slog.Info("verifyManifest", "digest", digest, "ok", ok)
	return ok
}

func verifyManifestList(img string, tag string) bool {
	// return false on fatal error, true otherwise
	// a fatal error causes the catalog entry to be removed

	slog.Info("verifyManifestList", "img", img, "tag", tag)
        digest, err := tagToDigestFromDb(img, tag)
        if err != nil {
                slog.Error("verifyManifestList tagToDigestFromDb", "err", err)
		// a temporary error, like a db server with problems
		str := fmt.Sprintf("WARNING image: %s cannot read manifest %s", img, digest)
		insertVerifyMessage(str)
                return true
        }
        manifest, err := manifestFromDb(img, digest)
        if err != nil {
                slog.Error("verifyManifestList manifestFromDb", "err", err)
		// a temporary error, like a db server with problems
		str := fmt.Sprintf("WARNING image: %s cannot read manifest %s", img, digest)
		insertVerifyMessage(str)
                return true
        }
	if manifest.MediaType == "application/vnd.docker.distribution.manifest.list.v2+json" ||
           manifest.MediaType == "application/vnd.oci.image.index.v1+json" {
                // manifest list
                var manL goregistry.JsonManifestListT
                err = json.Unmarshal(manifest.Data, &manL)
                if err != nil {
                        slog.Info("GCManifestList unmarshal", "err", err)
			// manifestlist garbled
			str := fmt.Sprintf("FATAL image: %s cannot parse manifest %s", img, digest)
			insertVerifyMessage(str)
                        return false
                }

		ok, _ := verifyBlob(img, digest)

		for _, entry := range manL.Manifest {
			descr := fmt.Sprintf("arch: %s os: %s", entry.Platform.Architecture, entry.Platform.Os)
			ok = ok && verifyManifest(img, entry.Digest, descr)
		}
		slog.Info("verifyManifestList", "img", img, "tag", tag, "ok", ok)
		return ok
        } else if manifest.MediaType == "application/vnd.docker.distribution.manifest.v2+json" ||
                  manifest.MediaType == "application/vnd.oci.image.manifest.v1+json" {
                // single manifest
		ok := verifyManifest(img, digest, "")
		if ok {
			slog.Info("verifyManifestList", "img", img, "digest", digest, "ok", ok)
		} else {
			slog.Error("verifyManifestList", "img", img, "digest", digest, "ok", ok)
		}
		return ok
        } else if manifest.MediaType == "" {
                slog.Error("verifyManifestList manifestFromDb no rows")
		// manifest is missing
		str := fmt.Sprintf("FATAL image: %s cannot find manifest %s", img, digest)
		insertVerifyMessage(str)
                return false
        } else {
                // something completely different
                slog.Error("verifyManifestList ignoring", "MediaType", manifest.MediaType)
                return true
        }

        // not reached
        return true
}

func imageBlacklisted(img string) bool {
	list := strings.Split(Env.BlackList,",")

	// loop over the regular expressions in the blacklist
	for _, pattern := range list {
		matched, err := regexp.Match(pattern, []byte(img))
		if err != nil {
			slog.Info("imageBlacklisted", "image", img, "err", err)
			continue
		}
		if matched {
			slog.Info("imageBlacklisted", "image", img, "pattern", pattern, "return", true)
			return true
		}
	}
	slog.Info("imageBlacklisted", "image", img, "return", false)
	return false
}

func main() {

	start := time.Now()
        getEnv()
        err := InitDb()
        if err != nil {
                slog.Error("main", "err", err)
                return
        }
	defer db.Close()

	startMsg := fmt.Sprintf("verify started version: %s go: %s", "Development-version", "Golang-version")
	slog.Info(startMsg)
        insertVerifyMessage(startMsg)

	list, err := repositoriesFromDb()
	if err != nil {
		slog.Error("main.catalog", "err", err)
	}
	slog.Info("main.catalog", "matched", list)

	for _, img := range list {
		if imageBlacklisted(img) {
			slog.Info("main skipping blacklisted image", "image", img)
			message := fmt.Sprintf("verify of %s skipped, present on blacklist", img)
			insertVerifyMessage(message)
			continue
		}
		tagList, err := tagsFromDb(img)
		if err != nil {
			slog.Error("main.tagsFromDb", "err", err)
			continue
		}
		for _, tag := range tagList {
			slog.Info("main", "img", img, "tag", tag)
			ok := verifyManifestList(img, tag)
			slog.Info("main", "img", img, "tag", tag, "ok", ok)
			if ! ok {
				_, err := deleteManifestFromDb(img, tag)
				if err != nil {
					slog.Error("main deleteManifestFromDb", "err", err)
				} else {
					message := fmt.Sprintf("verify of %s:%s failed, catalog entry removed", img, tag)
					insertVerifyMessage(message)
				}
			}
		}
	}
	elapsed := time.Since(start)
        message := fmt.Sprintf("verify finished, runtime %s", elapsed.String())
        insertVerifyMessage(message)


}
