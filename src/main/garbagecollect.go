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
	"slices"
	"strings"
	"time"
)

func GCManifest(img string, digest string) []string {
	// returns a list of referenced digests for a manifest
	var list = []string{}
	var man goregistry.JsonManifestT

        slog.Info("GCManifest", "img", img, "digest", digest)
	manifest, err := manifestFromDb(img, digest)
	if err != nil {
		slog.Error("GCManifest manifestFromDb", "err", err)
		return []string{}
	}
	err = json.Unmarshal(manifest.Data, &man)
	if err != nil {
		slog.Info("GCManifest unmarshal", "err", err)
		return []string{}
	}

        for _, layer := range man.Layers {
                slog.Info("GCManifest", "used", layer.Digest)
		list = append(list, layer.Digest)
        }
        slog.Info("GCManifest config digest", "used", man.Config.Digest)
	list = append(list, man.Config.Digest)

        slog.Info("GCManifest manifest itself", "used", digest)
	list = append(list, digest)

	return list
}

func GCManifestList(img string, tag string) []string {
	// returns a list of referenced digests for a manifestlist
	var list = []string{}

        slog.Info("GCManifestList", "img", img, "tag", tag)
	digest, err := tagToDigestFromDb(img, tag)
	if err != nil {
		slog.Error("GCManifestList tagToDigestFromDb", "err", err)
		return []string{}
	}
	manifest, err := manifestFromDb(img, digest)
	if err != nil {
		slog.Error("GCManifestList manifestFromDb", "err", err)
		return []string{}
	}

	if manifest.MediaType == "application/vnd.docker.distribution.manifest.list.v2+json" ||
           manifest.MediaType == "application/vnd.oci.image.index.v1+json" {
		// manifest list
		var manL goregistry.JsonManifestListT
		err = json.Unmarshal(manifest.Data, &manL)
		if err != nil {
			slog.Info("GCManifestList unmarshal", "err", err)
			return []string{}
		}
		for _, entry := range manL.Manifest {
			lst := GCManifest(img, entry.Digest)
			list = append(list, lst...)
		}
		list = append(list, digest)
		slog.Info("GCManifestList", "list", list)
		return list
	} else if manifest.MediaType == "application/vnd.docker.distribution.manifest.v2+json" ||
	          manifest.MediaType == "application/vnd.oci.image.manifest.v1+json" {
		// single manifest
                list = GCManifest(img, digest)
		slog.Info("GCManifestList", "list", list)
                return list
	} else if manifest.MediaType == "" {
		slog.Error("GCManifestList manifestFromDb no rows")
		return []string{}
	} else {
		// something completely different
		slog.Error("GCManifestList ignoring", "MediaType", manifest.MediaType)
		return []string{}
	}

	// not reached
	return []string{}
}

func GCImage(img string) []string {
	var list = []string{}

	tagList, err := tagsFromDb(img)
	if err != nil {
		slog.Error("GCImage", "err", err)
		return []string{}
	}

	for _, tag := range tagList {
		slog.Info("GCImage", "img", img, "tag", tag)
		lst := GCManifestList(img, tag)
		list = append(list, lst...)
	}
	return list
}

func removeUnused(img string, usedList []string, storedList []string) {
	for _, digest := range storedList {
		if ! slices.Contains(usedList, digest) {
			slog.Info("removeUnused", "removing", digest)
			_, err := deleteBlob(img, digest)
			if err != nil {
				slog.Error("removeUnused", "err", err)
			} else {
				slog.Info("removeUnused", "img", img, "digest", digest)
				message := fmt.Sprintf("removed digest %s of image %s", digest, img)
				insertGCMessage(message)
			}
		}
	}
}

func removeUnusedBlobs(catalogList []string, blobList []string) {
	// remove entries from the blob_store table with names that are not present in the catalog

	for _, name := range blobList {
		if ! slices.Contains(catalogList, name) {
			slog.Info("removeUnusedBlobs", "removing", name)
			cnt, err := deleteBlobByName(name)
			if err != nil {
				slog.Error("removeUnusedBlobs", "err", err)
			} else {
				slog.Info("removeUnusedBlobs", "removed blobs", cnt)
				message := fmt.Sprintf("removed %d digests of removed image %s", cnt, name)
				insertGCMessage(message)
			}
		}
	}
}

func garbagecollectOldImages() {
	days := Env.ImageCleanupDays
	if days == 0 {
		slog.Info("garbagecollectOldImages skipping")
		return
	}

	oldImages, err := listOldImages(days)
        if err != nil {
                slog.Error("garbagecollectOldImages listOldImages", "err", err)
		return
        }

        for _, img := range oldImages {
		_, err := deleteManifestFromDb(img.Name, img.Tag)
		if err != nil {
			slog.Error("garbagecollectOldImages deleteManifestFromDb", "err", err)
			break
		}
		slog.Info("garbagecollectOldImages", "name", img.Name, "tag", img.Tag, "lastpush", img.Ts)
		message := fmt.Sprintf("removed %s:%s lastpush: %s reason old age", img.Name, img.Tag, img.Ts)
		insertGCMessage(message)
	}
}

func garbagecollectUnusedImages() {
	days := Env.NotUsedCleanupDays
	if days == 0 {
		slog.Info("garbagecollectUnusedImages skipping")
		return
	}

	oldImages, err := listUnusedImages(days)
        if err != nil {
                slog.Error("garbagecollectUnusedImages listUnusedImages", "err", err)
		return
        }

        for _, img := range oldImages {
		_, err := deleteManifestFromDb(img.Name, img.Tag)
		if err != nil {
			slog.Error("garbagecollectUnusedImages deleteManifestFromDb", "err", err)
			break
		}
		slog.Info("garbagecollectUnusedImages", "name", img.Name, "tag", img.Tag, "lastpull", img.Ts)
		message := fmt.Sprintf("removed %s:%s lastpull: %s reason not used", img.Name, img.Tag, img.Ts)
		insertGCMessage(message)
	}
}

func garbagecollectUploads() {
	oldUploads, err := listOldUploadSessions(Env.UploadCleanupHours)
        if err != nil {
                slog.Error("garbagecollectUploads listOldUploadSessions", "err", err)
		return
        }

        for _, img := range oldUploads {
		_, err := deleteBlob(img.Name, img.Tag)
		if err != nil {
			slog.Error("garbagecollectUploads deleteBlob", "err", err)
			break
		}
		slog.Info("garbagecollectUploads", "name", img.Name, "tag", img.Tag, "ts", img.Ts)
		message := fmt.Sprintf("removed %s:%s timestamp: %s reason expired upload", img.Name, img.Tag, img.Ts)
		insertGCMessage(message)
	}
}

func garbagecollectUnusedDigests() {

	catalogList, err := repositoriesFromDb()
        if err != nil {
                slog.Error("garbagecollectUnusedDigests repositoriesFromDb", "err", err)
		return
        }
        slog.Info("garbagecollectUnusedDigests", "nrnames", len(catalogList))

        for _, img := range catalogList {
		usedList := GCImage(img)
		storedList , err := listBlobs(img)
		if err != nil {
			slog.Error("garbagecollectUnusedDigests listBlobs", "err", err)
			continue
		}
		removeUnused(img, usedList, storedList)
        }
}

func garbagecollectDanglingDigests() {

	catalogList, err := repositoriesFromDb()
        if err != nil {
                slog.Error("garbagecollectDanglingDigests repositoriesFromDb", "err", err)
		return
        }

        slog.Info("garbagecollectUnusedDigests", "nrnames", len(catalogList))
	usedList, err := listImgOfBlobs()
	if err != nil {
		slog.Error("garbagecollectDanglingDigests listImgOfBlobs", "err", err)
	} else {
		removeUnusedBlobs(catalogList, usedList)
	}
}

func isCacheEntry(image string) bool {
	list := strings.Split(Env.CacheDirs,",")
	
	for _, pattern := range list {
		matched, err := regexp.Match(pattern, []byte(image))
		if err != nil {
			slog.Info("isCacheEntry", "image", image, "err", err)
			continue
		}
		if matched {
			slog.Info("isCacheEntry", "image", image, "pattern", pattern, "return", true)
			return true
		}
	}
	slog.Info("isCacheEntry", "image", image, "return", false)
	return false
}

func garbagecollectCache() {
	days := Env.CacheTtlDays
	if days == 0 {
		slog.Info("garbagecollectCache skipping")
		return
	}

	oldImages, err := listOldImages(days)
        if err != nil {
                slog.Error("garbagecollectCache listOldImages", "err", err)
		return
        }

        for _, img := range oldImages {

		if isCacheEntry(img.Name) {
			_, err := deleteManifestFromDb(img.Name, img.Tag)
			if err != nil {
				slog.Error("garbagecollectCache deleteManifestFromDb", "err", err)
				break
			}
			slog.Info("garbagecollectCache", "name", img.Name, "tag", img.Tag, "lastpush", img.Ts)
			message := fmt.Sprintf("removed %s:%s lastpush: %s reason expired cache", img.Name, img.Tag, img.Ts)
			insertGCMessage(message)
		}
	}
}

func garbageCollect() {
	start := time.Now()

	// cleanup expired cache entries
	garbagecollectCache()

	// cleanup old images
	garbagecollectOldImages()

	// cleanup unused images
	garbagecollectUnusedImages()

	// cleanup unused digests for each image
	garbagecollectUnusedDigests()

	// cleanup upload table
	garbagecollectUploads()

	// cleanup digests of images that are no longer present
	garbagecollectDanglingDigests()

	// cleanup verify table
	cnt, err := cleanupVerifyMessages(Env.VerifyMsgCleanupDays)
	if err != nil {
		slog.Error("garbageCollect cleanupVerifyMessages", "err", err)
	} else {
		slog.Info("garbageCollect", "removed verify messages", cnt)
		message := fmt.Sprintf("removed %d verify messages", cnt)
		insertGCMessage(message)
	}

	// cleanup garbagecollector table
	cnt, err = cleanupGCMessages(Env.GcMsgCleanupDays)
	if err != nil {
		slog.Error("garbageCollect cleanupGCMessages", "err", err)
	} else {
		slog.Info("garbageCollect", "removed garbagecollector messages", cnt)
		message := fmt.Sprintf("removed %d garbagecollector messages", cnt)
		insertGCMessage(message)
	}
	elapsed := time.Since(start)
	message := fmt.Sprintf("finished garbagecollector, runtime %s", elapsed.String())
	insertGCMessage(message)
	slog.Info("garbageCollect finished")
}

func main() {

	getEnv()
	err := InitDb()
	if err != nil {
		slog.Error("main", "err", err)
		return
	}
	defer db.Close()

	startMsg := fmt.Sprintf("garbagecollect started version: %s go: %s", "Development-version", "Golang-version")
        slog.Info(startMsg)
        insertGCMessage(startMsg)

	garbageCollect()
}
