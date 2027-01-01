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
        "crypto/sha256"
        "fmt"
        _ "github.com/go-sql-driver/mysql"
        "github.com/gin-gonic/gin"
        "log/slog"
        "net/http"
        "strings"
)

func getManifests(c *gin.Context, name string, tag string) {
        manifest, err := manifestFromDb(name, tag)
	if err != nil {
		slog.Error("getManifests", "err", err, "status", http.StatusInternalServerError)
		c.JSON(http.StatusInternalServerError, gin.H{ "error": err, })
		return
	}
	_, err = updateLastPull(name, tag)
	if err != nil {
		slog.Error("getManifests", "err", err, "status", http.StatusInternalServerError)
		c.JSON(http.StatusInternalServerError, gin.H{ "error": err, })
		return
	}
        slog.Info("manifests", "name", name, "tag", tag, "digest", manifest.Digest, "mediatype", manifest.MediaType, "manifest", manifest.Data)

	for _, entry := range c.Request.Header.Values("accept") {
                slog.Info("getManifests", "accept header", entry)
		for _, str := range strings.Split(entry,",") {

			accept := strings.TrimSpace(str)
			slog.Info("getManifests", "accept str", accept)
			if accept == manifest.MediaType {
				c.Header("Content-Type", manifest.MediaType)
				c.Header("Docker-Content-Digest", manifest.Digest)
				c.Data(http.StatusOK, manifest.MediaType, manifest.Data)
				slog.Info("getManifests", "status", http.StatusOK)
				return
			}
		}
        }

	slog.Error("getManifests", "status", http.StatusNotFound)
        c.JSON(http.StatusNotFound, gin.H{"error":"wrong manifest type"})
}

func headManifests(c *gin.Context, name string, reference string) {

        manifest, err := manifestFromDb(name, reference)
	if err != nil {
		slog.Error("headManifests", "err", err, "status", http.StatusInternalServerError)
		c.JSON(http.StatusInternalServerError, gin.H{ "error": err, })
		return
	}
        slog.Info("headManifests", "name", name, "reference", reference, "digest", manifest.Digest, "mediatype", manifest.MediaType, "manifest", manifest.Data)

	for _, entry := range c.Request.Header.Values("accept") {
                slog.Info("headManifests", "accept header", entry)
		for _, str := range strings.Split(entry,",") {

			accept := strings.TrimSpace(str)
			slog.Info("headManifests", "accept", accept, "manifest.MediaType", manifest.MediaType)
			if accept == manifest.MediaType {
				c.Header("Content-Type", manifest.MediaType)
				c.Header("Content-Length", fmt.Sprintf("%d", len(manifest.Data)))
				c.Header("Docker-Content-Digest", manifest.Digest)
				c.JSON(http.StatusOK, gin.H{ })
				slog.Info("headManifests", "status", http.StatusOK)
				return
			}
		}
        }

	slog.Error("headManifests", "status", http.StatusNotFound)
        c.JSON(http.StatusNotFound, gin.H{"error":"wrong manifest type"})
}

func putManifests(c *gin.Context, name string, reference string) {

        slog.Info("putManifests", "name", name, "reference", reference)
        mediaType := c.GetHeader("Content-Type")
        slog.Info("putManifests", "Content-Type", mediaType)
        raw, err := c.GetRawData()
        if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{ "error": err, })
		slog.Error("putManifests c.GetRawData", "err", err, "status", http.StatusInternalServerError)
                return
        }

        // compute digest
        sum := sha256.Sum256(raw)
        digest := fmt.Sprintf("sha256:%x", sum)

	// if this image has a tag(and should be stored in the catalog) check if it is immutable
	if ! strings.HasPrefix(reference, "sha256:") && isImmutable(name, reference) {
		slog.Error("putManifests isImmutable", "status", http.StatusForbidden)
		msg := fmt.Sprintf("Access denied: image %s is immutable", name)
		c.JSON(http.StatusForbidden, gin.H{ "error": msg, })
		return
	}

        // insert manifest blob if not present
	present, err := blobPresent(name, digest)
        if err != nil {
                slog.Error("putManifests checkBlob", "err", err, "status", http.StatusInternalServerError)
                c.JSON(http.StatusInternalServerError, gin.H{ "error": err, })
                return
        }

        if ! present {
		slog.Info("putManifests manifest not in blob_store, inserting")
		_, err = insertBlob(name, digest, mediaType, raw)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{ "error": err, })
			slog.Error("putManifests insertBlob", "err", err, "status", http.StatusInternalServerError)
			return
		}
        }

        // if reference = version number instead of hash, update catalog
        slog.Info("putManifests", "reference", reference, "hasprefix", strings.HasPrefix(reference, "sha256:"))
        if ! strings.HasPrefix(reference, "sha256:") {
                _, err = insertManifest(name, reference, digest)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{ "error": err, })
			slog.Error("putManifests c.GetRawData", "err", err, "status", http.StatusInternalServerError)
			return
		}

		_, err = updateLastPush(name, reference)
		if err != nil {
			slog.Error("putManifests", "err", err, "status", http.StatusInternalServerError)
			c.JSON(http.StatusInternalServerError, gin.H{ "error": err, })
			return
		}
        }

	slog.Info("putManifests", "status", http.StatusCreated)
        c.Header("Location", "/v2/" + name + "/manifests/" + reference)
        c.Header("Docker-Content-Digest", digest)
        c.JSON(http.StatusCreated, gin.H{ })
}

func deleteManifests(c *gin.Context, name string, reference string) {
	count, err := deleteManifestFromDb(name, reference)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{ "error": err, })
		slog.Error("deleteManifests", "err", err, "status", http.StatusInternalServerError)
		return
	}

        if count == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error":"manifest not found"})
		slog.Error("deleteManifests", "count", count, "status", http.StatusNotFound)
		return
	}

	slog.Info("deleteManifests", "status", http.StatusAccepted)
        c.JSON(http.StatusAccepted, gin.H{ })
}
