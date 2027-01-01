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
	"go-simpler.org/env"
        "log/slog"
        "os"
)

type (
	EnvT struct {
		CachePort            int      `env:"CACHE_PORT,required"`
		CacheDir             string   `env:"CACHE_DIR,required"`
		CacheParent          string   `env:"CACHE_PARENT,required"`
		CacheParentScheme    string   `env:"CACHE_PARENT_SCHEME,required"`
		CacheParentTlsVerify bool     `env:"CACHE_PARENT_TLSVERIFY,required"`
		CacheSrc             string   `env:"CACHE_SRC,required"`
		CacheSrcScheme       string   `env:"CACHE_SRC_SCHEME,required"`
		CacheSrcTlsVerify    bool     `env:"CACHE_SRC_TLSVERIFY,required"`
	}
)

var Env EnvT

func getEnv() {
	err := env.Load(&Env, nil); 
	if err != nil {
                slog.Error("getEnv", "env.Load", err)
                os.Exit(1)
        }

	slog.Info("getCacheEnv", "CACHE_PORT", Env.CachePort, "CACHE_DIR", Env.CacheDir)
	slog.Info("getCacheEnv", "CACHE_PARENT", Env.CacheParent, "CACHE_PARENT_SCHEME", Env.CacheParentScheme, "CACHE_PARENT_TLSVERIFY", Env.CacheParentTlsVerify)
	slog.Info("getCacheEnv", "CACHE_SRC", Env.CacheSrc, "CACHE_SRC_SCHEME", Env.CacheSrcScheme, "CACHE_SRC_TLSVERIFY", Env.CacheSrcTlsVerify)
}

