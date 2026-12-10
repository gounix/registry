/*
MIT License

Copyright (c) 2026 gounix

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
	"crypto/sha256"
	"fmt"
	"github.com/gounix/goregistry/v2"
	"log/slog"
	"regexp"
	"strings"
	"time"
)

func verifySum(image string, stored string, computed string) bool {
	if stored != computed {
		slog.Error("verifySum", "image", image, "stored", stored, "computed", computed, "ok", stored == computed)
		// invalid digest of a blob is a fatal error
		str := fmt.Sprintf("FATAL image: %s digest does not match", image)
		insertVerifyMessage(str)
	} else {
		slog.Info("verifySum", "image", image, "stored", stored, "computed", computed, "ok", stored == computed)
	}
	return stored == computed
}

func verifyBlob(srcReg goregistry.RegistryT, mediaType string, digest string) (bool, error) {
	// return false on fatal error so the image will be removed
	slog.Info("verifyBlob", "mediaType", mediaType, "digest", digest)
	blob, err := srcReg.GetBlob(mediaType, digest)
	if err != nil {
		slog.Error("verifyBlob", "mediaType", mediaType, "digest", digest, "err", err)
		// missing blob is a fatal error
		str := fmt.Sprintf("FATAL image: %s cannot read blob %s", srcReg.Image, digest)
		insertVerifyMessage(str)
		return false, err
	}
	sum := sha256.Sum256(blob.Raw)
	ok := verifySum(srcReg.Image, digest, fmt.Sprintf("sha256:%x", sum))
	slog.Info("verifyBlob", "mediaType", mediaType, "digest", digest, "ok", ok)
	return ok, nil
}

func verifyManifest(srcReg goregistry.RegistryT, mediaType string, digest string, descr string) bool {
	slog.Info("verifyManifest", "mediaType", mediaType, "digest", digest, "descr", descr)
	ret, err := srcReg.GetManifest(mediaType, digest)
	if err != nil {
		slog.Error("verifyManifest", "mediaType", mediaType, "digest", digest, "err", err)
		// missing manifest(for a specific architecture) is a warning
		str := fmt.Sprintf("WARNING image: %s cannot read manifest %s %s", srcReg.Image, digest, descr)
		insertVerifyMessage(str)
		return true
	}

	sum := sha256.Sum256(ret.Raw)
	ok := verifySum(srcReg.Image, ret.Digest, fmt.Sprintf("sha256:%x", sum))

	for _, layer := range ret.Json.Layers {
		slog.Info("layer", "used", layer.Digest)
		subOk, _ := verifyBlob(srcReg, layer.MediaType, layer.Digest)
		ok = ok && subOk
	}
	subOk, _ := verifyBlob(srcReg, ret.Json.Config.MediaType, ret.Json.Config.Digest)
	slog.Info("config", "used", ret.Json.Config.Digest)
	ok = ok && subOk

	slog.Info("verifyManifest", "mediaType", mediaType, "digest", digest, "ok", ok)
	slog.Info("manifest", "used", ret.Digest)
	return ok
}

func verifyManifestList(srcReg goregistry.RegistryT, img string, tag string) bool {

	slog.Info("verifyManifestList", "img", img, "tag", tag)
	ret, err := srcReg.GetManifestList(tag)
	if err != nil {
		ok := verifyManifest(srcReg, "application/vnd.docker.distribution.manifest.v2+json,application/vnd.oci.image.manifest.v1+json", tag, "")
		if ok {
			slog.Info("verifyManifestList", "img", img, "tag", tag, "ok", ok)
		} else {
			slog.Error("verifyManifestList", "img", img, "tag", tag, "ok", ok)
		}
		return ok
	}

	sum := sha256.Sum256(ret.Raw)
	ok := verifySum(srcReg.Image, ret.Digest, fmt.Sprintf("sha256:%x", sum))

	for _, entry := range ret.Json.Manifest {
		descr := fmt.Sprintf("arch: %s os: %s", entry.Platform.Architecture, entry.Platform.Os)
		ok = ok && verifyManifest(srcReg, entry.MediaType, entry.Digest, descr)
	}
	slog.Info("verifyManifestList", "img", img, "tag", tag, "ok", ok)
	return ok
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
	var reg goregistry.RegistryT

	start := time.Now()
        getEnv()
        err := InitDb()
        if err != nil {
                slog.Error("main", "err", err)
                return
        }

	startMsg := fmt.Sprintf("verify started version: %s go: %s", "Development-version", "Golang-version")
	slog.Info(startMsg)
        insertVerifyMessage(startMsg)

        reg.Scheme = Env.RegistryScheme
        reg.TlsVerify = Env.RegistryTlsverify
        reg.Host = Env.RegistryName
        reg.Image = ""
        reg.Regcred.User = ""
        reg.Regcred.Passwd = ""


	reg.AcquireCatalogToken()
	list, err := reg.GetCatalog(".*", false)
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
		reg.Image = img
		tagList,_ := reg.GetVersions("^.*$", false)
		for _, tag := range tagList {
			slog.Info("main", "img", img, "tag", tag)
			ok := verifyManifestList(reg, img, tag)
			slog.Error("main", "img", img, "tag", tag, "ok", ok)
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
        message := fmt.Sprintf("finished verify, runtime %s", elapsed.String())
        insertVerifyMessage(message)


}
