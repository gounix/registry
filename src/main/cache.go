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
	"crypto/tls"
	"fmt"
        "github.com/gin-gonic/gin"
	"github.com/gounix/goregistry/v2"
	"io"
	"log/slog"
        "net/http"
        "strings"
)

const (
	urlPattern = "%s://%s/v2/%s/%s/%s"
)

func srcReg(project string) goregistry.RegistryT {
	var reg goregistry.RegistryT

	reg.Scheme = Env.CacheSrcScheme
        reg.TlsVerify = Env.CacheSrcTlsVerify
        reg.Host = Env.CacheSrc
        reg.Image = project
        reg.Regcred.User = ""
        reg.Regcred.Passwd = ""

	err := reg.AcquireToken()
        if err != nil {
                slog.Error("srcReg get token", "err", err)
        }

        return reg
}

func dstReg(project string) goregistry.RegistryT {
	var reg goregistry.RegistryT

	reg.Scheme = Env.CacheParentScheme
        reg.TlsVerify = Env.CacheParentTlsVerify
        reg.Host = Env.CacheParent
        reg.Image = project
        reg.Regcred.User = ""
        reg.Regcred.Passwd = ""

	err := reg.AcquireToken()
        if err != nil {
                slog.Error("dstReg get token", "err", err)
        }

        return reg
}

func streamCopyBlob(mediaType string, project string, parentProject string, keyword string, digest string) {
	src := srcReg(project)
	dst := dstReg(parentProject)

        slog.Info("streamCopyBlob", "project", project, "digest", digest)

        // create a channel for transferring the blob
        ch := make(chan byte, chunkSize)

        // read blob from source
        go src.StreamReadBlob(mediaType, digest, ch, chunkSize)

        // get upload location from dst
        location, err := dst.PostBlob(mediaType, digest)
        if err != nil {
                slog.Error("streamCopyBlob PostBlob", "err", err)
                return
        }

        // upload blob to location
        location, err = dst.StreamWriteBlob(location, mediaType, digest, ch, chunkSize)
        if err != nil {
                // cancel upload
                dst.DelBlob(location, mediaType, digest)
                slog.Error("streamCopyBlob StreamWriteBlob", "err", err)
                return
        }

        // finish upload
        err = dst.PutBlob(location, mediaType, digest, nil)
        if err != nil {
                slog.Error("streamCopyBlob PutBlob", "err", err)
                return
        }

        slog.Info("streamCopyBlob OK")
}


func copyManifest(mediaType string, project string, parentProject string, keyword string, digest string) {
	src := srcReg(project)
	dst := dstReg(parentProject)

	slog.Info("copyManifest src", "src.Scheme", src.Scheme, "src.TlsVerify", src.TlsVerify, "src.Host", src.Host, "src.Image", src.Image)
	slog.Info("copyManifest src.GetManifest", "mediaType", mediaType, "project", project, "digest", digest)
	ret, err := src.GetManifest(mediaType, digest)
        if err != nil {
                slog.Error("copyManifest GetManifest", "err", err, "ret.Raw", ret.Raw)
                return 
        }

	slog.Info("copyManifest dst", "dst.Scheme", dst.Scheme, "dst.TlsVerify", dst.TlsVerify, "dst.Host", dst.Host, "dst.Image", dst.Image)
	slog.Info("copyManifest dst.PutManifest", "ret.Json.MediaType", ret.Json.MediaType, "parentProject", parentProject, "digest", digest)
	err = dst.PutManifest(ret.Json.MediaType, ret.Raw, digest)
        if err != nil {
                slog.Error("copyManifest PutManifest", "err", err)
                return
        }
}

func getAcceptHeader(c *gin.Context) string {
	var list = []string{}

	for _, entry := range c.Request.Header.Values("accept") {
		for _, str := range strings.Split(entry,",") {
			accept := strings.TrimSpace(str)
			list = append(list,accept)
		}
	}
	return strings.Join(list,",")
}

func doRequest(c *gin.Context, client *http.Client, req *http.Request, project string, parentProject string, keyword string, tag string) (*http.Response, bool) {
	// if OK, return status, if failed, send a detailed error to the client
	oldCode := 0
	for {
		slog.Info("doRequest", "method", req.Method, "url", req.URL, "header", req.Header)
		resp, err := client.Do(req)
		if err != nil {
			slog.Error("doRequest", "client.do error", err)
			c.JSON(http.StatusInternalServerError, gin.H{})
			return &http.Response{}, false
		}

		slog.Info("doRequest", "status", resp.StatusCode)
		if resp.StatusCode == http.StatusOK {
			// do not close, will be done in the caller
			return resp, true
		}
		if resp.StatusCode != http.StatusNotFound {
			c.JSON(resp.StatusCode, gin.H{})
			resp.Body.Close()
			return &http.Response{}, false
		}
		// only 404 comes here
		// the second 404 error is fatal, this means that the download failed
		if oldCode == 0 { // first failure
			oldCode = resp.StatusCode
			slog.Info("doRequest", "status", resp.StatusCode, "download", project)
			acceptHeader := getAcceptHeader(c)
			if keyword == "manifests" {
				copyManifest(acceptHeader, project, parentProject, keyword, tag)
			} else {
				streamCopyBlob(acceptHeader, project, parentProject, keyword, tag)
			}
			resp.Body.Close()
		} else { // second failure, quit
			slog.Info("doRequest failed", "status", resp.StatusCode)
			resp.Body.Close()
			c.JSON(http.StatusNotFound, gin.H{})
			return &http.Response{}, false
		}
	}
}

func cacheHeadManifests(c *gin.Context, project string, parentProject string, keyword string, tag string) {
	url := fmt.Sprintf(urlPattern, Env.CacheParentScheme, Env.CacheParent, parentProject, keyword, tag)
        slog.Info("cacheHeadManifests", "url", url)

        customTransport := http.DefaultTransport.(*http.Transport).Clone()
        customTransport.TLSClientConfig = &tls.Config{InsecureSkipVerify: ! Env.CacheParentTlsVerify}

        client := &http.Client{Transport: customTransport}
        req, _ := http.NewRequest("HEAD", url, nil)
	for _, entry := range c.Request.Header.Values("accept") {
		slog.Info("cacheHeadManifests", "accept header", entry)
		req.Header.Add("accept", entry)
	}

//        if registry.Token != "" {
//                req.Header.Add("Authorization", "Bearer " + string(registry.Token))
//        }

	resp, success := doRequest(c, client, req, project, parentProject, keyword, tag)
	if ! success {
		slog.Error("cacheHeadManifests", "success", success)
		c.JSON(http.StatusNotFound, gin.H{keyword:"load cache failed"})
		return
	}
	defer resp.Body.Close()
	c.Header("Content-Type", resp.Header.Get("Content-Type"))
	c.Header("Content-Length", resp.Header.Get("Content-Length"))
	c.Header("Docker-Content-Digest", resp.Header.Get("Docker-Content-Digest"))
	slog.Info("cacheHeadManifests","Content-Type", resp.Header.Get("Content-Type"),"Content-Length", resp.Header.Get("Content-Length"),"Docker-Content-Digest", resp.Header.Get("Docker-Content-Digest"))
	c.JSON(resp.StatusCode, gin.H{})
}

func cacheGetManifests(c *gin.Context, project string, parentProject string, keyword string, tag string) {
	url := fmt.Sprintf(urlPattern, Env.CacheParentScheme, Env.CacheParent, parentProject, keyword, tag)
        slog.Info("cacheGetManifests", "url", url)

        customTransport := http.DefaultTransport.(*http.Transport).Clone()
        customTransport.TLSClientConfig = &tls.Config{InsecureSkipVerify: ! Env.CacheParentTlsVerify}

        client := &http.Client{Transport: customTransport}
        req, _ := http.NewRequest("GET", url, nil)
	for _, entry := range c.Request.Header.Values("accept") {
		slog.Info("cacheGetManifests", "accept header", entry)
		req.Header.Add("accept", entry)
	}

//        if registry.Token != "" {
//                req.Header.Add("Authorization", "Bearer " + string(registry.Token))
//        }

	resp, success := doRequest(c, client, req, project, parentProject, keyword, tag)
	if ! success {
		slog.Error("cacheGetManifests", "success", success)
		c.JSON(http.StatusNotFound, gin.H{keyword:"load cache failed"})
		return
	}

	defer resp.Body.Close()
	w := c.Writer
	header := w.Header()
	header.Set("Content-Type", resp.Header.Get("Content-Type"))
	header.Set("Docker-Content-Digest", resp.Header.Get("Docker-Content-Digest"))
	header.Set("Transfer-Encoding", "chunked")
	slog.Info("cacheGetManifests","Content-Type", resp.Header.Get("Content-Type"),"Docker-Content-Digest", resp.Header.Get("Docker-Content-Digest"))
	w.WriteHeader(resp.StatusCode)

	buf := make([]byte, chunkSize)
	n, err := io.CopyBuffer(w, resp.Body, buf)
	if err != nil {
		slog.Error("cacheGetManifests io.CopyBuffer", "err", err)
	} else {
		slog.Info("cacheGetManifests io.CopyBuffer", "n", n)
	}
}

func cacheHeadRouter(c *gin.Context) {
        action := c.Param("action")
        list := strings.Split(action,"/")
        n := len(list)
        keyword := list[n-2]
        argument := list[n-1]
        project := strings.Join(list[1:n-2],"/")
	parentProjectStr := []string{Env.CacheDir, project}
	parentProject := strings.Join(parentProjectStr,"/")
        slog.Info("cacheHeadRouter", "parentProject", parentProject, "keyword", keyword, "argument", argument)
        switch keyword {
        case "manifests":
                cacheHeadManifests(c, project, parentProject, keyword, argument)
		slog.Info("cacheHeadRouter return")
                return
        case "blobs":
		slog.Error("cacheHeadRouter", "status", http.StatusNotImplemented)
		c.JSON(http.StatusNotImplemented, gin.H{})
                return
        }
	slog.Error("cacheHeadRouter", "status", http.StatusNotFound)
        c.JSON(http.StatusNotFound, gin.H{keyword:"illegal"})
}

func cacheGetRouter(c *gin.Context) {
        action := c.Param("action")

	// /v2/ endpoint
        if action == "/" {
                c.JSON(http.StatusOK, gin.H{})
                return
        }

        list := strings.Split(action,"/")
        n := len(list)
        keyword := list[n-2]
        argument := list[n-1]
        project := strings.Join(list[1:n-2],"/")
	parentProjectStr := []string{Env.CacheDir, project}
	parentProject := strings.Join(parentProjectStr,"/")
        slog.Info("cacheGetRouter", "parentProject", parentProject, "keyword", keyword, "argument", argument)
        switch keyword {
        case "manifests":
                cacheGetManifests(c, project, parentProject, keyword, argument)
		slog.Info("cacheGetRouter return")
                return
        case "blobs":
                cacheGetManifests(c, project, parentProject, keyword, argument)
		slog.Info("cacheGetRouter return")
                return
        case "tags":
		slog.Error("cacheGetRouter", "status", http.StatusNotImplemented)
		c.JSON(http.StatusNotImplemented, gin.H{})
                //getTags(c, project)
                return
        }
	slog.Error("cacheGetRouter", "status", http.StatusNotFound)
        c.JSON(http.StatusNotFound, gin.H{keyword:"illegal"})

}

func liveness(c *gin.Context) {
        slog.Info("liveness", "code", http.StatusOK, "message", "OK")
        c.JSON(http.StatusOK, gin.H{ "message": "OK" })
}

func readiness(c *gin.Context) {
	url := fmt.Sprintf("%s://%s/readiness", Env.CacheParentScheme, Env.CacheParent)
        slog.Info("readiness", "url", url)

        customTransport := http.DefaultTransport.(*http.Transport).Clone()
        customTransport.TLSClientConfig = &tls.Config{InsecureSkipVerify: ! Env.CacheParentTlsVerify}

        client := &http.Client{Transport: customTransport}
        req, _ := http.NewRequest("GET", url, nil)
	resp, err := client.Do(req)
	if err != nil {
		slog.Error("readiness", "client.do error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "registry not ready"})
		return
	}
	defer resp.Body.Close()

	slog.Info("readiness", "status", resp.StatusCode)
	if resp.StatusCode != http.StatusOK {
		slog.Error("readiness", "resp.StatusCode", resp.StatusCode)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "registry not ready"})
		return
	}
        c.JSON(http.StatusOK, gin.H{ "message": "OK", })
}

func main() {
	slog.Info("cache started", "version", "Development-version", "go", "Golang-version")
        getEnv()

        router := gin.Default()
	router.GET("/liveness", liveness)
	router.GET("/readiness", readiness)

        router.GET("/v2/*action", cacheGetRouter)
        router.HEAD("/v2/*action", cacheHeadRouter)

        // Start server 
	listen := fmt.Sprintf(":%d", Env.CachePort)
        router.Run(listen)

}

