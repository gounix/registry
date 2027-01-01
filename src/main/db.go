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
        "database/sql"
	"embed"
        "fmt"
        _ "github.com/go-sql-driver/mysql"
        "github.com/pressly/goose/v3"
	"go.rtnl.ai/x/randstr"
	"io"
        "log/slog"
	"strings"
        "time"
)

const (
	catalogTable = "catalog"
	blobTable    = "blob_store"
	gcTable      = "garbagecollector"
	verifyTable  = "verify"
)

type (
        repositoryList    []string
        tagList           []string
        BlobT struct {
                Digest    string
                MediaType string
                Data      []byte
        }
        ManifestT struct {
                Digest    string
                MediaType string
                Data      []byte
        }
	CheckBlobT struct {
		Digest    string
		MediaType string
		Size      int64
	}
	OldImageT struct {
		Name      string
		Tag       string
		Ts        string
	}
)

var (
        db *sql.DB
	//go:embed migrations/*.sql
	embedMigrations embed.FS
)


func InitDb() error {
        var err error
        dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s", Env.Dbuser, Env.Dbpasswd, Env.Dbserver, Env.Dbname)
        db, err = sql.Open(Env.Dbtype, dsn)
        if err != nil {
                slog.Error("db.InitDb mysql connect", "error", err)
                return err
        }
        db.SetConnMaxLifetime(time.Minute * 3)
        db.SetMaxOpenConns(10)
        db.SetMaxIdleConns(10)
        slog.Info("db.Initdb: connected", "database", Env.Dbname)

        pingErr := db.Ping()
        if pingErr != nil {
                slog.Error("db.InitDb ping error", "error", pingErr)
        }

        goose.SetBaseFS(embedMigrations)

        if err := goose.SetDialect(Env.Dbtype); err != nil {
                panic(err)
        }

        if err := goose.Up(db, "migrations"); err != nil {
                panic(err)
        }

        return nil
}

func PingDb() error {
        return db.Ping()
}

func repositoriesFromDb() (repositoryList, error) {
        var dummy []string

	start := time.Now()
	qid := randstr.AlphaLower(10)
        query := fmt.Sprintf("SELECT name FROM %s GROUP BY name", catalogTable)
        slog.Info("repositoriesFromDb", "qid", qid, "query", query)
        rows, err := db.Query(query)
        if err != nil {
                slog.Error("repositoriesFromDb mysql query", "qid", qid, "error", err)
                return dummy, err
        }
        defer rows.Close()

        var attrs = []string{}
        for rows.Next() {
                var attr string
                dberr := rows.Scan(&attr)
                if dberr != nil {
                        slog.Error("repositoriesFromDb: mysql scan", "qid", qid, "error", dberr)
                        return attrs, dberr
                }
                attrs = append(attrs, attr)
        }
	elapsed := time.Since(start)
        slog.Info("repositoriesFromDb", "qid", qid, "returning entries", len(attrs), "elapsed", elapsed.Seconds())
        return attrs, nil

}

func tagsFromDb(name string) (tagList, error) {
        var dummy []string

	start := time.Now()
	qid := randstr.AlphaLower(10)
        query := fmt.Sprintf("SELECT tag FROM %s WHERE name = '%s'", catalogTable, name)
        slog.Info("tagsFromDb", "qid", qid, "query", query)
        rows, err := db.Query(query)
        if err != nil {
                slog.Error("tagsFromDb mysql query", "qid", qid, "error", err)
                return dummy, err
        }
        defer rows.Close()

        var attrs = []string{}
        for rows.Next() {
                var attr string
                dberr := rows.Scan(&attr)
                if dberr != nil {
                        slog.Error("tagsFromDb: mysql scan", "qid", qid, "error", dberr)
                        return attrs, dberr
                }
                attrs = append(attrs, attr)
        }
	elapsed := time.Since(start)
        slog.Info("tagsFromDb", "qid", qid, "returning entries", len(attrs), "elapsed", elapsed.Seconds())
        return attrs, nil

}

func tagToDigestFromDb(name string, tag string) (string, error) {
        var digest string

	start := time.Now()
	qid := randstr.AlphaLower(10)
        query := fmt.Sprintf("SELECT digest FROM catalog WHERE name = '%s' AND tag = '%s'", name, tag)
        slog.Info("tagToDigestFromDb", "qid", qid, "query", query)
        rows := db.QueryRow(query)

        err := rows.Scan(&digest)
        if err != nil {
                slog.Error("tagToDigestFromDb: mysql scan", "qid", qid, "error", err)
                return "", err
        }
	elapsed := time.Since(start)
        slog.Info("tagToDigestFromDb", "qid", qid, "digest", digest, "elapsed", elapsed.Seconds())
        return digest, nil

}

func manifestFromDb(name string, tag string) (ManifestT, error) {
        var query string
        var attr ManifestT

	start := time.Now()
	qid := randstr.AlphaLower(10)
        if strings.HasPrefix(tag, "sha256:") {
                query = fmt.Sprintf("SELECT digest, mediatype, data FROM %s WHERE name = '%s' AND digest = '%s'", blobTable, name, tag)
        } else {
                query = fmt.Sprintf("SELECT c.digest, b.mediatype, b.data FROM %s AS c, %s AS b WHERE c.digest = b.digest AND c.name = '%s' AND c.tag = '%s'", catalogTable, blobTable, name, tag)
        }
        slog.Info("manifestFromDb", "qid", qid, "query", query)
	//
	rows := db.QueryRow(query)

        err := rows.Scan(&attr.Digest, &attr.MediaType, &attr.Data)
	if err == sql.ErrNoRows {
		slog.Info("manifestFromDb: mysql scan no rows", "qid", qid, "error", err)
		return ManifestT{}, nil
	}
        if err != nil {
		slog.Error("manifestFromDb: mysql scan", "qid", qid, "error", err)
		return ManifestT{}, err
        }

	elapsed := time.Since(start)
        slog.Info("manifestFromDb", "qid", qid, "digest", attr.Digest, "mediaType", attr.MediaType, "elapsed", elapsed.Seconds())
        return attr, nil
}

func deleteManifestFromDb(name string, reference string) (int64, error) {
        var stmt string

        if strings.HasPrefix(reference, "sha256:") {
                stmt = fmt.Sprintf("DELETE FROM %s WHERE name = '%s' AND digest = '%s'", catalogTable, name, reference)
	} else {
                stmt = fmt.Sprintf("DELETE FROM %s WHERE name = '%s' AND tag = '%s'", catalogTable, name, reference)
	}
        slog.Info("deleteManifestFromDb", "stmt", stmt)
        return ExecStmt(stmt)
}

func blobMetaFromDb(name string, digest string) (BlobT, error) {
        var attr = BlobT{}

	start := time.Now()
	qid := randstr.AlphaLower(10)
        query := fmt.Sprintf("SELECT UNIQUE(digest), mediatype FROM %s WHERE name = '%s' AND digest = '%s'", blobTable, name, digest)
        slog.Info("blobMetaFromDb", "qid", qid, "query", query)

	rows := db.QueryRow(query)

        err := rows.Scan(&attr.Digest, &attr.MediaType)
	if err == sql.ErrNoRows {
		slog.Info("blobMetaFromDb: mysql scan no rows", "qid", qid, "error", err)
		return BlobT{}, nil
	}
        if err != nil {
		slog.Error("blobMetaFromDb: mysql scan", "qid", qid, "error", err)
		return BlobT{}, err
        }

        elapsed := time.Since(start)
        slog.Info("blobMetaFromDb returning", "qid", qid, "elapsed", elapsed.Seconds())
        return attr, nil
}

func streamBlobFromDb(name string, digest string, w io.Writer) {

	start := time.Now()
	qid := randstr.AlphaLower(10)
        query := fmt.Sprintf("SELECT data FROM %s WHERE name = '%s' AND digest = '%s' ORDER BY id", blobTable, name, digest)
        slog.Info("streamBlobFromDb", "qid", qid, "query", query)
	rows, err := db.Query(query)
	if err != nil {
                slog.Error("streamBlobFromDb mysql query", "qid", qid, "error", err)
                return
        }
        defer rows.Close()

	var buf []byte
        for rows.Next() {

		startScan := time.Now()
                err := rows.Scan(&buf)
                if err != nil {
                        slog.Error("streamBlobFromDb: mysql scan", "qid", qid, "error", err)
                        return
                }
		scanTime := time.Since(startScan)

		startWrite := time.Now()
		w.Write(buf)
		writeTime := time.Since(startWrite)

		slog.Info("streamBlobFromDb", "qid", qid, "len", len(buf), "scanTime", scanTime.Seconds(), "writeTime", writeTime.Seconds())
        }
        elapsed := time.Since(start)
        slog.Info("streamBlobFromDb returning", "qid", qid, "elapsed", elapsed.Seconds())
        return 
}

func verifyDigestDb(name string, digest string) (bool, error) {
        var stored string
	var computed string

	start := time.Now()
	qid := randstr.AlphaLower(10)
	query := fmt.Sprintf("SELECT digest, CONCAT('sha256:',SHA2(GROUP_CONCAT(data ORDER BY id ASC SEPARATOR ''),256)) FROM %s WHERE digest = '%s' AND name = '%s'", blobTable, digest, name)
        slog.Info("verifyDigestDb", "qid", qid, "query", query)

	rows := db.QueryRow(query)

        err := rows.Scan(&stored, &computed)
        if err != nil {
		slog.Error("verifyDigestDb: mysql scan", "qid", qid, "error", err)
		return true, err
        }

	ret := (stored == computed)
	slog.Info("verifyDigestDb", "stored", stored, "computed", computed, "qid", qid)

        elapsed := time.Since(start)
        slog.Info("verifyDigestDb returning", "ret", ret, "qid", qid, "elapsed", elapsed.Seconds())
        return ret, nil
}

func ExecStmt(stmt string) (int64, error) {
        var err error
        var result sql.Result

	start := time.Now()
	qid := randstr.AlphaLower(10)
        slog.Info("db.execStmt", "qid", qid, "stmt", stmt)
	result, err = db.Exec(stmt)
        if err != nil {
                slog.Error("db.execStmt Exec", "qid", qid, "error", err)
                return 0, err
        }
        rows, err := result.RowsAffected()
        if err != nil {
                slog.Error("db.execStmt RowsAffected", "qid", qid, "error", err)
                return rows, err
        }
	elapsed := time.Since(start)
        slog.Info("db.execStmt", "qid", qid, "rows", rows, "elapsed", elapsed.Seconds())
        return rows, nil
}

func updateLastPull(name string, reference string) (int64, error) {
	var stmt string

        if strings.HasPrefix(reference, "sha256:") {
		stmt = fmt.Sprintf("UPDATE %s SET lastpull = NOW(), pullcount = pullcount + 1 where name = '%s' AND digest = '%s'", catalogTable, name, reference)
	} else {
		stmt = fmt.Sprintf("UPDATE %s SET lastpull = NOW(), pullcount = pullcount + 1 where name = '%s' AND tag = '%s'", catalogTable, name, reference)
	}
        slog.Info("updateLastPull", "stmt", stmt)
        return ExecStmt(stmt)
}

func updateLastPush(name string, reference string) (int64, error) {
	var stmt string

        if strings.HasPrefix(reference, "sha256:") {
		stmt = fmt.Sprintf("UPDATE %s SET lastpush = NOW(), pushcount = pushcount + 1 where name = '%s' AND digest = '%s'", catalogTable, name, reference)
	} else {
		stmt = fmt.Sprintf("UPDATE %s SET lastpush = NOW(), pushcount = pushcount + 1 where name = '%s' AND tag = '%s'", catalogTable, name, reference)
	}
        slog.Info("updateLastPush", "stmt", stmt)
        return ExecStmt(stmt)
}

func insertManifest(name string, tag string, digest string) (int64, error) {

        stmt := fmt.Sprintf("INSERT INTO %s (name, tag, digest) VALUES ('%s', '%s', '%s') ON DUPLICATE KEY UPDATE digest = '%s', lastpush = NOW()", catalogTable, name, tag, digest, digest)
        slog.Info("insertManifest", "stmt", stmt)
        return ExecStmt(stmt)
}

func insertUpload(name string, uuid string) (int64, error) {
        stmt := fmt.Sprintf("INSERT INTO %s (name, digest) VALUES ('%s', '%s')", blobTable, name, uuid)
        slog.Info("insertUpload", "stmt", stmt)
        return ExecStmt(stmt)
}

// rename the digest that contains the upload string to the real digest
func storeUploadedBlob(uuid string, mediaType string, digest string) (int64, error) {

        stmt := fmt.Sprintf("UPDATE %s SET digest = '%s', mediatype = '%s' WHERE digest = '%s'", blobTable, digest, mediaType, uuid)
        slog.Info("storeUploadedBlob", "stmt", stmt)
        return ExecStmt(stmt)
}

// insert another blob part
func updateUpload(name string, uuid string, blob []byte) (int64, error) {
	start := time.Now()
	qid := randstr.AlphaLower(10)
        slog.Info("updateUpload", "qid", qid, "size", len(blob))
        stmt := fmt.Sprintf("INSERT INTO %s (name, digest, data) VALUES ('%s', '%s', ?)", blobTable, name, uuid)
        slog.Info("updateUpload", "qid", qid, "stmt", stmt)
        update, err := db.Prepare(stmt)
        if err != nil {
                slog.Error("updateUpload prepare", "qid", qid, "err", err)
                return 0, err
        }

        result, err := update.Exec(blob)
        update.Close()
        if err != nil {
                slog.Error("updateUpload Exec", "qid", qid, "err", err)
                return 0, err
        }
        rows, err := result.RowsAffected()
        if err != nil {
                slog.Error("updateUpload RowsAffected", "qid", qid, "err", err)
                return 0, err
        }
	elapsed := time.Since(start)
        slog.Info("updateUpload", "qid", qid, "rowsAffected", rows, "elapsed", elapsed.Seconds())
	return rows, nil
}

func checkBlob(name string, digest string) (CheckBlobT, error) {
        var attr CheckBlobT

	start := time.Now()
	qid := randstr.AlphaLower(10)
        query := fmt.Sprintf("SELECT IFNULL(digest,''), IFNULL(mediatype,''), IFNULL(SUM(IFNULL(OCTET_LENGTH(data),0)),0) from %s WHERE name = '%s' AND digest = '%s'", blobTable, name, digest)
        slog.Info("checkBlob", "qid", qid, "query", query)
	rows := db.QueryRow(query)

        err := rows.Scan(&attr.Digest, &attr.MediaType, &attr.Size)
	if err == sql.ErrNoRows {
		slog.Info("checkBlob: mysql scan no rows", "qid", qid, "error", err)
		return CheckBlobT{}, nil
	}
        if err != nil {
		slog.Error("checkBlob: mysql scan", "qid", qid, "error", err)
		return CheckBlobT{}, err
        }

	elapsed := time.Since(start)
        slog.Info("checkBlob", "qid", qid, "digest", attr.Digest, "mediatype", attr.MediaType, "size", attr.Size, "elapsed", elapsed.Seconds())
        return attr, nil
}

func blobPresent(name string, digest string) (bool, error) {
        var count int64

	start := time.Now()
	qid := randstr.AlphaLower(10)
        query := fmt.Sprintf("SELECT COUNT(digest) FROM %s WHERE name = '%s' AND digest = '%s'", blobTable, name, digest)
        slog.Info("blobPresent", "qid", qid, "query", query)
	rows := db.QueryRow(query)

        err := rows.Scan(&count)
        if err != nil {
		slog.Error("blobPresent: mysql scan", "qid", qid, "error", err)
		return false, err
        }

	elapsed := time.Since(start)
        slog.Info("blobPresent", "qid", qid, "count", count, "elapsed", elapsed.Seconds())
        return (count != int64(0)), nil
}

// only used to store manifests
func insertBlob(name string, digest string, mediaType string, blob []byte) (int64, error) {

	start := time.Now()
	qid := randstr.AlphaLower(10)
        slog.Info("insertBlob", "qid", qid, "digest", digest, "mediaType", mediaType, "size", len(blob))
	stmt := fmt.Sprintf("INSERT INTO %s (name, digest, mediatype, data) VALUES ('%s', '%s', '%s', ?)", blobTable, name, digest, mediaType)
        slog.Info("insertBlob", "qid", qid, "stmt", stmt)
        insert, err := db.Prepare(stmt)
        if err != nil {
                slog.Error("insertBlob prepare", "qid", qid, "err", err)
                return 0, err
        }
        defer insert.Close()

	result, err := insert.Exec(blob)
        if err != nil {
                slog.Error("insertBlob Exec", "qid", qid, "err", err)
                return 0, err
        }

        rows, err := result.RowsAffected()
        if err != nil {
                slog.Error("insertBlob RowsAffected", "qid", qid, "err", err)
                return 0, err
        }
	elapsed := time.Since(start)
        slog.Info("insertBlob", "qid", qid, "rowsAffected", rows, "elapsed", elapsed.Seconds())
	return rows, nil
}

func listBlobs(name string) ([]string, error) {
	start := time.Now()
	qid := randstr.AlphaLower(10)
        query := fmt.Sprintf("SELECT digest FROM %s where name = '%s'", blobTable, name)
        slog.Info("listBlobs", "qid", qid, "query", query)
        rows, err := db.Query(query)
        if err != nil {
                slog.Error("listBlobs mysql query", "qid", qid, "error", err)
                return []string{}, err
        }
        defer rows.Close()

        var digestList []string
        for rows.Next() {
		var str string
                dberr := rows.Scan(&str)
                if dberr != nil {
                        slog.Error("listBlobs: mysql scan", "qid", qid, "error", dberr)
                        return []string{}, dberr
                }
		digestList = append(digestList, str)
        }
	elapsed := time.Since(start)
        slog.Info("listBlobs", "qid", qid, "digestList entries", len(digestList), "elapsed", elapsed.Seconds())
        return digestList, nil
}

func listImgOfBlobs() ([]string, error) {
	start := time.Now()
	qid := randstr.AlphaLower(10)
        query := fmt.Sprintf("SELECT UNIQUE(name) FROM %s", blobTable)
        slog.Info("listImgOfBlobs", "qid", qid, "query", query)
        rows, err := db.Query(query)
        if err != nil {
                slog.Error("listImgOfBlobs mysql query", "qid", qid, "error", err)
                return []string{}, err
        }
        defer rows.Close()

        var nameList []string
        for rows.Next() {
		var str string
                dberr := rows.Scan(&str)
                if dberr != nil {
                        slog.Error("listImgOfBlobs: mysql scan", "qid", qid, "error", dberr)
                        return []string{}, dberr
                }
		nameList = append(nameList, str)
        }
	elapsed := time.Since(start)
        slog.Info("listImgOfBlobs", "qid", qid, "nameList", nameList, "elapsed", elapsed.Seconds())
        return nameList, nil
}

func deleteBlob(name string, digest string) (int64, error) {

        stmt := fmt.Sprintf("DELETE FROM %s WHERE name = '%s' AND digest = '%s'", blobTable, name, digest)
        slog.Info("deleteBlob", "stmt", stmt)

        return ExecStmt(stmt)
}

func deleteBlobByName(name string) (int64, error) {

        stmt := fmt.Sprintf("DELETE FROM %s WHERE name = '%s'", blobTable, name)
        slog.Info("deleteBlob", "stmt", stmt)

        return ExecStmt(stmt)
}

// garbagecollector functions
func insertGCMessage(message string) (int64, error) {

        stmt := fmt.Sprintf("INSERT INTO %s (message, ts) VALUES ('%s', NOW())", gcTable, message)
        slog.Info("insertGCMessage", "stmt", stmt)

        return ExecStmt(stmt)
}

func cleanupGCMessages(interval int) (int64, error) {

        stmt := fmt.Sprintf("DELETE FROM %s WHERE ts < NOW() - INTERVAL %d DAY", gcTable, interval)
        slog.Info("cleanupGCMessages", "stmt", stmt)

        return ExecStmt(stmt)
}

func listOldUploadSessions(hours int) ([]OldImageT, error) {
        var oldImages []OldImageT

	start := time.Now()
	qid := randstr.AlphaLower(10)
        query := fmt.Sprintf("SELECT name, digest, ts FROM %s WHERE ts < NOW() - INTERVAL %d HOUR AND digest NOT LIKE 'sha256:%%'", blobTable, hours)
        slog.Info("listOldUploadSessions", "qid", qid, "query", query)
        rows, err := db.Query(query)
        if err != nil {
                slog.Error("listOldUploadSessions mysql query", "qid", qid, "error", err)
                return oldImages, err
        }
        defer rows.Close()

        for rows.Next() {
		var image OldImageT
                err = rows.Scan(&image.Name, &image.Tag, &image.Ts)
                if err != nil {
                        slog.Error("listOldUploadSessions: mysql scan", "qid", qid, "error", err)
                        return oldImages, err
                }
		oldImages = append(oldImages, image)
        }
	elapsed := time.Since(start)
        slog.Info("listOldUploadSessions", "qid", qid, "images", len(oldImages), "elapsed", elapsed.Seconds())
        return oldImages, nil
}

func listOldOrUnusedImages(column string, days int) ([]OldImageT, error) {
        var oldImages []OldImageT

	start := time.Now()
	qid := randstr.AlphaLower(10)
        query := fmt.Sprintf("SELECT name, tag, %s FROM %s WHERE %s < NOW() - INTERVAL %d DAY", column, catalogTable, column, days)
        slog.Info("listOldOrUnusedImages", "qid", qid, "query", query)
        rows, err := db.Query(query)
        if err != nil {
                slog.Error("listOldOrUnusedImages mysql query", "qid", qid, "error", err)
                return oldImages, err
        }
        defer rows.Close()

        for rows.Next() {
		var image OldImageT
                err = rows.Scan(&image.Name, &image.Tag, &image.Ts)
                if err != nil {
                        slog.Error("listOldOrUnusedImages: mysql scan", "qid", qid, "error", err)
                        return oldImages, err
                }
		oldImages = append(oldImages, image)
        }
	elapsed := time.Since(start)
        slog.Info("listOldOrUnusedImages", "qid", qid, "images", len(oldImages), "elapsed", elapsed.Seconds())
        return oldImages, nil
}

func listOldImages(days int) ([]OldImageT, error) {
	return listOldOrUnusedImages("lastpush", days)
}

func listUnusedImages(days int) ([]OldImageT, error) {
	return listOldOrUnusedImages("lastpull", days)
}

// verify functions
func insertVerifyMessage(message string) (int64, error) {

        stmt := fmt.Sprintf("INSERT INTO %s (message) VALUES ('%s')", verifyTable, message)
        slog.Info("insertVerifyMessage", "stmt", stmt)

        return ExecStmt(stmt)
}

func cleanupVerifyMessages(interval int) (int64, error) {

        stmt := fmt.Sprintf("DELETE FROM %s WHERE ts < NOW() - INTERVAL %d DAY", verifyTable, interval)
        slog.Info("cleanupVerifyMessages", "stmt", stmt)

        return ExecStmt(stmt)
}
