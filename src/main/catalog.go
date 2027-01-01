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
        _ "github.com/go-sql-driver/mysql"
        "github.com/gin-gonic/gin"
        "log/slog"
        "net/http"
)

func v2(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{})
}

func catalog(c *gin.Context) {
        rep, err := repositoriesFromDb()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{ "error": err, })
		slog.Error("catalog", "err", err)
		return
	}

	slog.Info("catalog", "repositories", rep)
	c.JSON(http.StatusOK, gin.H{
		"repositories": rep,
	})
}

func getTags(c *gin.Context, project string) {
        tag, err := tagsFromDb(project)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{ "error": err, })
		slog.Error("getTags", "err", err)
		return
	}

	slog.Info("tags", "project", project)
	c.JSON(http.StatusOK, gin.H{
		"name": project,
		"tags": tag,
	})
}
