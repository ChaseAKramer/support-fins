// Packs ../web (or the folder given) into web.zip, which main.go embeds.
package main

import (
	"archive/zip"
	"io/fs"
	"log"
	"os"
)

func main() {
	out, err := os.Create("web.zip")
	check(err)
	z := zip.NewWriter(out)
	src := os.DirFS(webDir())
	check(fs.WalkDir(src, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(src, p)
		if err != nil {
			return err
		}
		return add(z, p, b)
	}))
	b, err := os.ReadFile("../LICENSE")
	check(err)
	check(add(z, "LICENSE.txt", b))
	check(z.Close())
	check(out.Close())
}

// webDir is ../web, or the folder given.
func webDir() string {
	if len(os.Args) > 1 {
		return os.Args[1]
	}
	return "../web"
}

func add(z *zip.Writer, name string, b []byte) error {
	w, err := z.Create(name)
	if err == nil {
		_, err = w.Write(b)
	}
	return err
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
