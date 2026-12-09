// Copyright 2026-present Kuei-chun Chen. All rights reserved.
// bson2json.go

package keyhole

import (
	"bufio"
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/simagix/gox"
	"github.com/simagix/keyhole/mdb"
	"go.mongodb.org/mongo-driver/bson"
)

// splitBSONDocuments splits a byte slice of concatenated BSON documents into
// individual documents using their 4-byte little-endian length prefix.
func splitBSONDocuments(data []byte) [][]byte {
	var docs [][]byte
	for len(data) >= 4 {
		size := int(binary.LittleEndian.Uint32(data[:4]))
		if size < 5 || size > len(data) {
			break
		}
		docs = append(docs, data[:size])
		data = data[size:]
	}
	return docs
}

// jsonDocSeparator separates pretty-printed JSON documents in an editable
// .json file.
const jsonDocSeparator = "---"

// BSONToJSONFile reads a gzipped file of concatenated BSON documents and writes
// an editable .json file of pretty-printed Extended JSON documents separated by
// `---` lines so that a user can review what data leaves the cluster and
// replace or redact sensitive values by hand. Returns the output filename.
func BSONToJSONFile(filename string) (string, error) {
	var err error
	var fd *bufio.Reader
	if fd, err = gox.NewFileReader(filename); err != nil {
		return "", err
	}

	os.Mkdir(outdir, 0755)
	ofile := fmt.Sprintf(`%v/%v.json`, outdir, strings.Replace(filepath.Base(filename), ".bson.gz", "", 1))
	var fh *os.File
	if fh, err = os.Create(ofile); err != nil {
		return ofile, err
	}
	defer fh.Close()

	writer := bufio.NewWriter(fh)
	data, err := io.ReadAll(fd)
	if err != nil {
		return ofile, err
	}
	for i, raw := range splitBSONDocuments(data) {
		var doc bson.M
		if err = bson.Unmarshal(raw, &doc); err != nil {
			break
		}
		var buf []byte
		if buf, err = bson.MarshalExtJSONIndent(doc, false, false, "", "  "); err != nil {
			break
		}
		if i > 0 {
			writer.WriteString(jsonDocSeparator + "\n")
		}
		writer.Write(buf)
		writer.WriteByte('\n')
	}
	writer.Flush()
	if err != nil {
		return ofile, err
	}
	return ofile, nil
}

// JSONToBSONFile reads an edited .json file produced by BSONToJSONFile
// (pretty-printed Extended JSON documents separated by `---` lines), converts
// it back to a gzipped BSON file that maobi can visualize, and returns the
// output filename and file content.
func JSONToBSONFile(filename string) (string, []byte, error) {
	var err error
	var fd *bufio.Reader
	if fd, err = gox.NewFileReader(filename); err != nil {
		return "", nil, err
	}

	os.Mkdir(outdir, 0755)
	basename := filepath.Base(filename)
	basename = strings.Replace(basename, ".json", ".bson.gz", 1)
	ofile := fmt.Sprintf(`%v/%v`, outdir, basename)
	i := 1
	for mdb.DoesFileExist(ofile) {
		ext := filepath.Ext(basename[:len(basename)-len(".gz")]) // ".bson"
		ofile = fmt.Sprintf(`%v/%v.%d.bson.gz`, outdir, strings.TrimSuffix(basename, ext+".gz"), i)
		i++
	}

	var fh *os.File
	if fh, err = os.Create(ofile); err != nil {
		return ofile, nil, err
	}
	gzWriter := gzip.NewWriter(fh)

	data, err := io.ReadAll(fd)
	if err != nil {
		fh.Close()
		return ofile, nil, err
	}
	for _, chunk := range strings.Split(string(data), jsonDocSeparator+"\n") {
		chunk = strings.TrimSpace(chunk)
		if chunk == "" {
			continue
		}
		var doc bson.M
		if err = bson.UnmarshalExtJSON([]byte(chunk), false, &doc); err != nil {
			fh.Close()
			return ofile, nil, fmt.Errorf("invalid extended JSON: %w", err)
		}
		var buf []byte
		if buf, err = bson.Marshal(doc); err != nil {
			fh.Close()
			return ofile, nil, err
		}
		gzWriter.Write(buf)
	}
	gzWriter.Close()
	fh.Close()

	if data, err = os.ReadFile(ofile); err != nil {
		return ofile, nil, err
	}
	return ofile, data, nil
}
