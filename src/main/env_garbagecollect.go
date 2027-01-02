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
		Dbserver             string   `env:"MARIADB_SERVER,required"`
		Dbuser               string   `env:"MARIADB_USER,required"`
		Dbpasswd             string   `env:"MARIADB_PASSWORD,required"`
		Dbname               string   `env:"MARIADB_DATABASE,required"`
		Dbtype               string   `env:"DBTYPE" default:"mysql"`
		UploadCleanupHours   int      `env:"UPLOAD_CLEANUP_HOURS,required"`
		VerifyMsgCleanupDays int      `env:"VERIFY_MSG_CLEANUP_DAYS,required"`
		GcMsgCleanupDays     int      `env:"GC_MSG_CLEANUP_DAYS,required"`
		ImageCleanupDays     int      `env:"IMAGE_CLEANUP_DAYS,required"`
		NotUsedCleanupDays   int      `env:"NOT_USED_CLEANUP_DAYS,required"`
		CacheTtlDays         int      `env:"CACHE_TTL_DAYS,required"`
		CacheDirs            string   `env:"CACHE_DIRS,required"`
	}
)

var Env EnvT

func getEnv() {
	err := env.Load(&Env, nil); 
	if err != nil {
                slog.Error("getEnv", "env.Load", err)
                os.Exit(1)
        }

        slog.Info("getEnv", "DBTYPE", Env.Dbtype, "MARIADB_SERVER", Env.Dbserver, "MARIADB_USER", Env.Dbuser, "MARIADB_PASSWORD", "<masked>", "MARIADB_DATABASE", Env.Dbname)
	slog.Info("getEnv", "UPLOAD_CLEANUP_HOURS", Env.UploadCleanupHours, "VERIFY_MSG_CLEANUP_DAYS", Env.VerifyMsgCleanupDays, "GC_MSG_CLEANUP_DAYS", Env.GcMsgCleanupDays)
	slog.Info("getEnv", "IMAGE_CLEANUP_DAYS", Env.ImageCleanupDays, "NOT_USED_CLEANUP_DAYS", Env.NotUsedCleanupDays)
	slog.Info("getEnv", "CACHE_TTL_DAYS", Env.CacheTtlDays, "CACHE_DIRS", Env.CacheDirs)
}
