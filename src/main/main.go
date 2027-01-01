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
	"net/http"
	"log/slog"
)

func liveness(c *gin.Context) {
	slog.Info("main.liveness", "code", http.StatusOK, "message", "OK")
	c.JSON(http.StatusOK, gin.H{ "message": "OK" })
}

func readiness(c *gin.Context) {

	message := "OK"
	code := http.StatusOK

	err := PingDb()
	if err != nil {
		message = err.Error()
		code = http.StatusInternalServerError
		slog.Error("main.readiness", "code", code, "message", message)
	} else {
		slog.Info("main.readiness", "code", code, "message", message)
	}
	c.JSON(code, gin.H{ "message": message, })
}

func main() {
	slog.Info("registry started", "version", "Development-version", "go", "Golang-version")
        getEnv()

        // setup database
        InitDb()

        router := gin.Default()
	router.GET("/liveness", liveness)
	router.GET("/readiness", readiness)

        router.GET("/v2/*action", myGetRouter)
        router.HEAD("/v2/*action", myHeadRouter)
        router.PUT("/v2/*action", myPutRouter)
        router.POST("/v2/*action", myPostRouter)
        router.PATCH("/v2/*action", myPatchRouter)
        router.DELETE("/v2/*action", myDeleteRouter)
        router.OPTIONS("/v2/*action", myOptionsRouter)

        // Start server on port 8080 (default)
        router.Run(":8080")

}

