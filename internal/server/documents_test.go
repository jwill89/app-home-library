package server

import (
	"bytes"
	"encoding/json"
	"image"
	"image/jpeg"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"

	"homelibrary/internal/catalog"
)

// A photo added to a paper is served without what its camera wrote in it, and an image that
// can't be made out is refused in words of its own.
func TestUploadedPhoto(t *testing.T) {
	a := newApp(t)
	me := owner(t, a)
	paper, err := json.Marshal(catalog.DocumentInput{Kind: "handout", Title: "Field notes", Authors: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	doc := decode[catalog.Document](t, me.expect(http.MethodPost, "/api/v1/documents", string(paper), http.StatusCreated))
	files := "/api/v1/documents/" + strconv.FormatInt(doc.ID, 10) + "/files"
	upload := func(photo []byte) *httptest.ResponseRecorder {
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		part, _ := mw.CreateFormFile("file", "Page.jpg")
		_, _ = part.Write(photo)
		_ = mw.Close()
		r := me.request(http.MethodPost, files, body.String())
		r.Header.Set("Content-Type", mw.FormDataContentType())
		return me.serve(r)
	}

	var plain bytes.Buffer
	if err := jpeg.Encode(&plain, image.NewGray(image.Rect(0, 0, 32, 16)), nil); err != nil {
		t.Fatal(err)
	}
	comment := "\xff\xfe\x00\x0ftaken at home" // its size, 15, counts itself
	w := upload(slices.Concat(plain.Bytes()[:2], []byte(comment), plain.Bytes()[2:]))
	if w.Code != http.StatusOK {
		t.Fatalf("upload: %d %s", w.Code, w.Body.String())
	}
	kept := decode[catalog.Document](t, w).Files[0]
	got := me.expect(http.MethodGet, files+"/"+strconv.FormatInt(kept.ID, 10), "", http.StatusOK)
	if !bytes.Equal(got.Body.Bytes(), plain.Bytes()) || kept.Size != int64(plain.Len()) {
		t.Errorf("the photo came back as %d bytes, and is said to be %d, of %d", got.Body.Len(), kept.Size, plain.Len())
	}

	w = upload([]byte("\xff\xd8\xff\xd9"))
	var p struct{ Detail string }
	if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil || w.Code != http.StatusUnprocessableEntity || p.Detail == "" {
		t.Errorf("a damaged image: %d %s", w.Code, w.Body.String())
	}
}
