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
	"go-simpler.org/env"
        "log/slog"
        "os"
)

type (
	EnvT struct {
		Dbserver             string   `env:"DBSERVER,required"`
		Dbuser               string   `env:"DBUSER,required"`
		Dbpasswd             string   `env:"DBPASSWD,required"`
		Dbname               string   `env:"DBNAME,required"`
		Dbtype               string   `env:"DBTYPE" default:"mysql"`
		RegistryScheme       string   `env:"REGISTRY_SCHEME,required"`
		RegistryTlsverify    bool     `env:"REGISTRY_TLSVERIFY,required"`
		RegistryName         string   `env:"REGISTRY_NAME,required"`
		UploadCleanupHours   int      `env:"UPLOAD_CLEANUP_HOURS,required"`
		VerifyMsgCleanupDays int      `env:"VERIFY_MSG_CLEANUP_DAYS,required"`
		GcMsgCleanupDays     int      `env:"GC_MSG_CLEANUP_DAYS,required"`
	}
)

var Env EnvT

func getEnv() {
	err := env.Load(&Env, nil); 
	if err != nil {
                slog.Error("getEnv", "env.Load", err)
                os.Exit(1)
        }

        slog.Info("getEnv", "DBTYPE", Env.Dbtype, "DBSERVER", Env.Dbserver, "DBUSER", Env.Dbuser, "DBPASSWD", "<masked>", "DBNAME", Env.Dbname)
	slog.Info("getEnv", "REGISTRY_SCHEME", Env.RegistryScheme, "REGISTRY_TLSVERIFY", Env.RegistryTlsverify, "REGISTRY_NAME", Env.RegistryName)
	slog.Info("getEnv", "UPLOAD_CLEANUP_HOURS", Env.UploadCleanupHours, "VERIFY_MSG_CLEANUP_DAYS", Env.VerifyMsgCleanupDays, "GC_MSG_CLEANUP_DAYS", Env.GcMsgCleanupDays)
}
