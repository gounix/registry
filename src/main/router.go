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
        "github.com/gin-gonic/gin"
        "log/slog"
        "net/http"
        "strings"
)

func commonHeaders(c *gin.Context) {
	c.Header("Access-Control-Allow-Origin", Env.AccessControlAllowOrigin)
	c.Header("Access-Control-Allow-Methods", "GET,PUT,POST,PATCH,HEAD,DELETE,OPTIONS")
	c.Header("Access-Control-Allow-Headers", "Authorization,Accept,Cache-Control")
	c.Header("Access-Control-Expose-Headers", "Docker-Content-Digest")
	c.Header("Access-Control-Max-Age", "86400")

	c.Header("Docker-Distribution-Api-Version", "registry/2.0")
}

func myGetRouter(c *gin.Context) {
        action := c.Param("action")

	commonHeaders(c)
        // /v2/ endpoint
        if action == "/" {
                v2(c)
                return
        }

        if action == "/_catalog" {
                catalog(c)
                return
        }

        list := strings.Split(action,"/")
        n := len(list)
        keyword := list[n-2]
        argument := list[n-1]
        project := strings.Join(list[1:n-2],"/")
        slog.Info("myGetRouter", "project", project, "keyword", keyword, "argument", argument)
        switch keyword {
        case "manifests":
                getManifests(c, project, argument)
                return
        case "blobs":
                getBlobs(c, project, argument)
                return
        case "tags":
                getTags(c, project)
                return
        }
        c.JSON(http.StatusNotFound, gin.H{keyword:"illegal"})

}

func myHeadRouter(c *gin.Context) {
        action := c.Param("action")
	commonHeaders(c)
        list := strings.Split(action,"/")
        n := len(list)
        keyword := list[n-2]
        digest := list[n-1]
        name := strings.Join(list[1:n-2],"/")
        slog.Info("myHeadRouter", "name", name, "keyword", keyword, "digest", digest)
        switch keyword {
        case "manifests":
                headManifests(c, name, digest)
                return
        case "blobs":
                headBlobs(c, name, digest)
                return
        }
        c.JSON(http.StatusNotFound, gin.H{keyword:"illegal"})
}

func myPutRouter(c *gin.Context) {
        action := c.Param("action")
	commonHeaders(c)
        list := strings.Split(action,"/")
        n := len(list)
        keyword := list[n-2]
        argument := list[n-1]
        project := strings.Join(list[1:n-2],"/")
        slog.Info("myPutRouter", "project", project, "keyword", keyword, "argument", argument)
        if keyword == "manifests" {
                putManifests(c, project, argument)
                return
        }

        // put blobs has more arguments
        keyword = list[n-3]
        argument = list[n-2]
        uuid := list[n-1]
        project = strings.Join(list[1:n-3],"/")
        slog.Info("myPutRouter", "project", project, "keyword", keyword, "argument", argument, "uuid", uuid)
        if keyword == "blobs" && argument == "uploads" {
                putBlobs(c, project, uuid)
                return
        }
        slog.Error("myPutRouter", "illegalKeyword", keyword, "argment", argument)
        c.JSON(http.StatusNotFound, gin.H{keyword:"illegal"})
}

func myPostRouter(c *gin.Context) {
        action := c.Param("action")
	commonHeaders(c)
        list := strings.Split(action,"/")
        n := len(list)
        // url has a trailing /, so n is 1 higher than other urls
        keyword := list[n-3]
        argument := list[n-2]
        name := strings.Join(list[1:n-3],"/")
        slog.Info("myPostRouter", "name", name, "keyword", keyword, "argument", argument)
        if keyword == "blobs" && argument == "uploads" {
                postBlobs(c, name)
                return
        }
        slog.Error("myPostRouter", "illegalKeyword", keyword, "argment", argument)
        c.JSON(http.StatusNotFound, gin.H{keyword:"illegal"})
}

func myPatchRouter(c *gin.Context) {
        action := c.Param("action")
	commonHeaders(c)
        list := strings.Split(action,"/")
        n := len(list)
        keyword := list[n-3]
        argument := list[n-2]
        uuid := list[n-1]
        name := strings.Join(list[1:n-3],"/")
        slog.Info("myPatchRouter", "name", name, "keyword", keyword, "argument", argument, "uuid", uuid)
        if keyword == "blobs" && argument == "uploads" {
                patchBlobs(c, name, uuid)
                return
        }
        slog.Error("myPatchRouter", "illegalKeyword", keyword, "argment", argument)
        c.JSON(http.StatusNotFound, gin.H{keyword:"illegal"})
}

func myDeleteRouter(c *gin.Context) {
        action := c.Param("action")
	commonHeaders(c)
        list := strings.Split(action,"/")
        n := len(list)
        keyword := list[n-2]
        argument := list[n-1]
        name := strings.Join(list[1:n-2],"/")
        slog.Info("myDeleteRouter", "name", name, "keyword", keyword, "argument", argument)
        if keyword == "manifests" {
                deleteManifests(c, name, argument)
                return
        }
        slog.Error("myDeleteRouter", "illegalKeyword", keyword, "argment", argument)
        c.JSON(http.StatusNotFound, gin.H{keyword:"illegal"})
}

// required by CORS
func myOptionsRouter(c *gin.Context) {
	// Loop over header names
	for name, values := range c.Request.Header {
		// Loop over all values for the name.
		for _, value := range values {
			slog.Info("myOptionsRouter request header", "name", name, "value", value)
		}
	}
	commonHeaders(c)
	c.JSON(http.StatusNoContent, gin.H{})
}

