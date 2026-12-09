// Copyright 2026-present Kuei-chun Chen. All rights reserved.
// bson2json_test.go

package keyhole

import (
	"bufio"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/simagix/gox"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func createTestBSONFile(t *testing.T, dir string) string {
	t.Helper()
	docs := []bson.M{
		{"keyhole": "test-version", "cluster": "test-cluster", "Host": "localhost:27017"},
		{"_id": primitive.NewObjectID(), "ns": "demo.favorites", "email": "john.doe@example.com", "count": int32(42)},
		{"_id": "doc-2", "createdAt": primitive.NewDateTimeFromTime(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)),
			"tags": []string{"a", "b"}, "nested": bson.M{"ssn": "123-45-6789"}},
	}
	ofile := filepath.Join(dir, "test-stats.bson.gz")
	fh, err := os.Create(ofile)
	if err != nil {
		t.Fatal(err)
	}
	gzWriter := gzip.NewWriter(fh)
	for _, doc := range docs {
		buf, err := bson.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		gzWriter.Write(buf)
	}
	gzWriter.Close()
	fh.Close()
	return ofile
}

func TestBSONToJSONToBSONRoundTrip(t *testing.T) {
	dir := t.TempDir()
	infile := createTestBSONFile(t, dir)

	// bson.gz -> editable json
	jsonFile, err := BSONToJSONFile(infile)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(jsonFile)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), jsonDocSeparator+"\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 JSON documents, got %v", len(lines))
	}
	for _, line := range lines {
		if !strings.HasPrefix(strings.TrimSpace(line), "{") || !strings.HasSuffix(strings.TrimSpace(line), "}") {
			t.Fatalf("invalid extended JSON document: %v", line)
		}
	}
	if !strings.Contains(string(data), "\n  \"cluster\"") {
		t.Fatalf("expected pretty-printed JSON, got: %v", string(data)[:200])
	}
	// user reviews and replaces sensitive values in the JSON
	edited := strings.ReplaceAll(string(data), "john.doe@example.com", "redacted")
	edited = strings.ReplaceAll(edited, "123-45-6789", "XXX-XX-XXXX")
	editedFile := filepath.Join(dir, "edited-stats.json")
	if err = os.WriteFile(editedFile, []byte(edited), 0644); err != nil {
		t.Fatal(err)
	}

	// edited json -> bson.gz for maobi
	outfile, _, err := JSONToBSONFile(editedFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(outfile, ".bson.gz") {
		t.Fatalf("expected .bson.gz output, got %v", outfile)
	}

	// verify contents and BSON types survive the round trip
	var fd *bufio.Reader
	if fd, err = gox.NewFileReader(outfile); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(outfile)
	buf, err := io.ReadAll(fd)
	if err != nil {
		t.Fatal(err)
	}
	var docs []bson.M
	for _, raw := range splitBSONDocuments(buf) {
		doc := bson.M{}
		if err = bson.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		docs = append(docs, doc)
	}
	if len(docs) != 3 {
		t.Fatalf("expected 3 BSON documents, got %v", len(docs))
	}
	if docs[1]["email"] != "redacted" {
		t.Fatalf("expected redacted email, got %v", docs[1]["email"])
	}
	if docs[2]["nested"].(bson.M)["ssn"] != "XXX-XX-XXXX" {
		t.Fatalf("expected redacted ssn, got %v", docs[2]["nested"].(bson.M)["ssn"])
	}
	createdAt, ok := docs[2]["createdAt"].(primitive.DateTime)
	if !ok {
		t.Fatalf("expected primitive.DateTime, got %T", docs[2]["createdAt"])
	}
	if createdAt.Time().UTC() != time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC) {
		t.Fatalf("unexpected date value %v", createdAt.Time())
	}
	if _, ok = docs[1]["_id"].(primitive.ObjectID); !ok {
		t.Fatalf("expected primitive.ObjectID, got %T", docs[1]["_id"])
	}
}

func TestGenerateHTMLReport(t *testing.T) {
	dir := t.TempDir()
	infile := createTestBSONFile(t, dir)

	// from .bson.gz
	ofile, err := GenerateHTMLReport(infile)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(ofile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "MongoDB Cluster Report") {
		t.Fatal("report header not found")
	}
	if !strings.Contains(string(data), `"test-cluster"`) {
		t.Fatal("cluster data not embedded")
	}
	if got := strings.Count(string(data), "</script>"); got != 2 {
		t.Fatalf("expected 2 script closing tags, got %v", got)
	}

	// from edited .json
	jsonFile, err := BSONToJSONFile(infile)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = GenerateHTMLReport(jsonFile); err != nil {
		t.Fatal(err)
	}
}
