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
	"fmt"
        "github.com/gounix/goregistry/v2"
        "log/slog"
	"slices"
	"time"
)

func GCManifest(reg goregistry.RegistryT, mediaType string, digest string) []string {
	// returns a list of referenced digests for a manifest
	var list = []string{}

        slog.Info("GCManifest", "mediaType", mediaType, "digest", digest)
        ret, err := reg.GetManifest(mediaType, digest)
        if err != nil {
                slog.Error("GCManifest", "mediaType", mediaType, "digest", digest, "err", err)
                return list
        }

        for _, layer := range ret.Json.Layers {
                slog.Info("GCManifest", "used", layer.Digest)
		list = append(list, layer.Digest)
        }
        slog.Info("GCManifest", "used", ret.Json.Config.Digest)
	list = append(list, ret.Json.Config.Digest)

        slog.Info("GCManifest", "used", ret.Digest)
	list = append(list, ret.Digest)

	return list
}

func GCManifestList(reg goregistry.RegistryT, img string, tag string) []string {
	// returns a list of referenced digests for a manifestlist
	var list = []string{}

        slog.Info("GCManifestList", "img", img, "tag", tag)
        ret, err := reg.GetManifestList(tag)
        if err != nil {
                list = GCManifest(reg, "application/vnd.docker.distribution.manifest.v2+json,application/vnd.oci.image.manifest.v1+json", tag)
		slog.Info("GCManifestList", "list", list)
                return list
        }

        for _, entry := range ret.Json.Manifest {
		lst := GCManifest(reg, entry.MediaType, entry.Digest)
		list = append(list, lst...)
        }
	list = append(list, ret.Digest)
        slog.Info("GCManifestList", "list", list)
	return list
}

func GCImage(reg goregistry.RegistryT, img string) []string {
	var list = []string{}

	reg.Image = img
	tagList,_ := reg.GetVersions("^.*$", false)
	for _, tag := range tagList {
		slog.Info("GCImage", "img", img, "tag", tag)
		lst := GCManifestList(reg, img, tag)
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

func garbageCollect(reg goregistry.RegistryT) {
	start := time.Now()
	reg.AcquireCatalogToken()
        catalogList, err := reg.GetCatalog(".*", false)
        if err != nil {
                slog.Error("garbageCollect reg.GetCatalog", "err", err)
		return
        }
        slog.Info("garbageCollect", "names", catalogList)

	// cleanup unused digests for each image
        for _, img := range catalogList {
		usedList := GCImage(reg, img)
		storedList , err := listBlobs(img)
		if err != nil {
			slog.Error("garbageCollect listBlobs", "err", err)
			continue
		}
		removeUnused(img, usedList, storedList)
        }

	// cleanup upload table
	cnt, err := cleanupUploadSessions(Env.UploadCleanupHours)
	if err != nil {
		slog.Error("garbageCollect cleanupUploadSessions", "err", err)
	} else {
		slog.Info("garbageCollect", "removed upload sessions", cnt)
		message := fmt.Sprintf("removed %d upload sessions", cnt)
		insertGCMessage(message)
	}

	// cleanup digests of images that are no longer present
	usedList, err := listImgOfBlobs()
	if err != nil {
		slog.Error("garbageCollect listImgOfBlobs", "err", err)
	} else {
		removeUnusedBlobs(catalogList, usedList)
	}

	// cleanup verify table
	cnt, err = cleanupVerifyMessages(Env.VerifyMsgCleanupDays)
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
}

func main() {
	var reg goregistry.RegistryT

	getEnv()
	err := InitDb()
	if err != nil {
		slog.Error("main", "err", err)
		return
	}

	startMsg := fmt.Sprintf("garbagecollect started version: %s go: %s", "Development-version", "Golang-version")
        slog.Info(startMsg)
        insertGCMessage(startMsg)

        reg.Scheme = Env.RegistryScheme
        reg.TlsVerify = Env.RegistryTlsverify
        reg.Host = Env.RegistryName
        reg.Image = ""
        reg.Regcred.User = ""
        reg.Regcred.Passwd = ""

	garbageCollect(reg)
}
