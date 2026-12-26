package mimetypes

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"strings"
)

//go:embed mimetypes.json
var mimetypes []byte

func NewMimeExt() *MimeExt {
	me := &MimeExt{}
	me.Init()
	return me
}

type MimeExt struct {
	ext2mime map[string][]string
	mime2ext map[string][]string
}

func (mimeExt *MimeExt) Add(mime, ext string) {
	if _, ok := mimeExt.mime2ext[mime]; !ok {
		mimeExt.mime2ext[mime] = []string{}
	}
	mimeExt.mime2ext[mime] = append(mimeExt.mime2ext[mime], ext)

	if _, ok := mimeExt.ext2mime[ext]; !ok {
		mimeExt.ext2mime[ext] = []string{}
	}
	mimeExt.ext2mime[ext] = append(mimeExt.ext2mime[ext], mime)
}

func (mimeExt *MimeExt) GetExt(mime string) []string {
	exts, ok := mimeExt.mime2ext[mime]
	if !ok {
		return []string{"bin"}
	}
	return exts
}

func (mimeExt *MimeExt) GetMime(ext string) []string {
	mimes, ok := mimeExt.ext2mime[ext]
	if !ok {
		return []string{"application/octet-stream"}
	}
	return mimes
}

func (mimeExt *MimeExt) SPrintMime2Ext() string {
	var result string
	for key, vals := range mimeExt.mime2ext {
		result += fmt.Sprintf("\"%s\": {\"%s\"},\n", key, strings.TrimRight(strings.Join(vals, "\", \""), "\""))
	}
	return result
}

func (mimeExt *MimeExt) SPrintExt2Mime() string {
	var result string
	for key, vals := range mimeExt.ext2mime {
		result += fmt.Sprintf("\"%s\": {\"%s\"},\n", key, strings.TrimRight(strings.Join(vals, "\", \""), "\""))
	}
	return result
}

type mimeEntry struct {
	Source       string   `json:"source"`
	Charset      string   `json:"charset,omitempty"`
	Compressible bool     `json:"compressible,omitempty"`
	Extensions   []string `json:"extensions,omitempty"`
}

func (mimeExt *MimeExt) Init() {
	mimeExt.mime2ext = map[string][]string{}
	mimeExt.ext2mime = map[string][]string{}
	mes := map[string]mimeEntry{}
	if err := json.Unmarshal(mimetypes, &mes); err != nil {
		log.Fatalf("cannot unmarshal mimetypes: %v", err)
	}
	for mt, data := range mes {
		for _, ext := range data.Extensions {
			mimeExt.Add(mt, ext)
		}
	}
}
