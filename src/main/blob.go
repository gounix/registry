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
        "fmt"
        _ "github.com/go-sql-driver/mysql"
        "github.com/gin-gonic/gin"
	"io"
        "log/slog"
        "net/http"
        "go.rtnl.ai/x/randstr"
)

func getBlobs(c *gin.Context, name string, digest string) {

        slog.Info("blobs", "name", name, "digest", digest)
        blob, err := blobMetaFromDb(name, digest)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{ "error": err, })
		slog.Error("getBlobs", "err", err)
		return
	}

	if blob.Digest == "" {
                slog.Info("getBlobs", "size", 0, "status", http.StatusNotFound)
                c.JSON(http.StatusNotFound, gin.H{"blob":"not found"})
                return
	}

	w := c.Writer
        header := w.Header()
        header.Set("Content-Type", blob.MediaType)
        header.Set("Docker-Content-Digest", digest)
        header.Set("Transfer-Encoding", "chunked")
        slog.Info("getBlobs","Content-Type", blob.MediaType,"Docker-Content-Digest", digest)
        w.WriteHeader(http.StatusOK)

	streamBlobFromDb(name, digest, w)
}

func headBlobs(c *gin.Context, name string, digest string) {
        cb, err := checkBlob(name, digest)
        if err != nil {
                slog.Error("headBlobs", "err", err)
		c.JSON(http.StatusInternalServerError, gin.H{ "error": err, })
                return
        }
        if cb.Size == 0{
                slog.Info("headBlobs", "size", cb.Size, "status", http.StatusNotFound)
                c.JSON(http.StatusNotFound, gin.H{"blob":"not found"})
                return
	}

	c.Header("Docker-Content-Digest", cb.Digest)
	c.Header("Content-Type", cb.MediaType)
	c.Header("Content-Length", fmt.Sprintf("%d", cb.Size))
	c.JSON(http.StatusOK, gin.H{ })
}

func putBlobs(c *gin.Context, name string, uuid string) {
        raw, err := c.GetRawData()
        if err != nil {
                slog.Error("putBlobs", "err", err)
		c.JSON(http.StatusInternalServerError, gin.H{ "error": err, })
                return
        }
	if len(raw) != 0 {
		// this call optionally contains the final data
		_, err = updateUpload(name, uuid, raw)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{ "error": err, })
			slog.Error("putBlobs", "err", err)
			return
		}
	}

        slog.Info("putBlobs", "len", len(raw))
        digest := c.Query("digest")
        slog.Info("putBlobs", "digest", digest)
        mediaType := c.GetHeader("Content-Type")
        slog.Info("putBlobs", "mediaType", mediaType)

	_, err = storeUploadedBlob(uuid, mediaType, digest)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{ "error": err, })
		slog.Error("putBlobs", "err", err)
                return
	}

        c.Header("Docker-Content-Digest", digest)
        c.Header("Location", fmt.Sprintf("/v2/%s/blobs/%s", name, digest))
        c.JSON(http.StatusCreated, gin.H{ })
}

func postBlobs(c *gin.Context, name string) {
        mediaType := c.GetHeader("Content-Type")
        slog.Info("postBlobs", "mediaType", mediaType)

        uuid := randstr.AlphaLower(10)
        slog.Info("postBlobs", "uuid", uuid)

        c.Header("Docker-Upload-UUID", uuid)
        c.Header("location", fmt.Sprintf("/v2/%s/blobs/uploads/%s", name, uuid))
        c.Header("Range", "0-0")
        c.JSON(http.StatusAccepted, gin.H{ })
}

func patchBlobs(c *gin.Context, name string, uuid string) {
        contentRange := c.GetHeader("Content-Range")
        slog.Info("patchBlobs", "contentRange", contentRange)

	buf := make([]byte, chunkSize)
	for {
		//n, err := c.Request.Body.Read(buf)
		n, err := io.ReadFull(c.Request.Body, buf)
		if n > 0 {
			slog.Info("patchBlobs", "readcount", n)
			chunk := buf[:n]
			// Process your chunk here (e.g., write to disk, hash, forward)
			_, err = updateUpload(name, uuid, chunk)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{ "error": err, })
				slog.Error("patchBlobs updateUpload", "err", err)
				return
			}
		}

		if err == io.EOF {
			slog.Info("patchBlobs EOF reached")
			break // End of stream reached
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			slog.Error("patchBlobs Body.Read", "err", err)
			return
		}
	}

        c.Header("Docker-Upload-UUID", uuid)
        c.Header("location", fmt.Sprintf("/v2/%s/blobs/uploads/%s", name, uuid))
        // eind apart opvragen
        c.Header("Range", "0-0")
        c.JSON(http.StatusAccepted, gin.H{ })
}

