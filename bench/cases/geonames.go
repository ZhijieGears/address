package cases

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
)

func Root() string {
	dir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "gear.yaml")); err == nil {
			return dir
		}
		up := filepath.Dir(dir)
		if up == dir {
			panic("no gear.yaml above the working directory")
		}
		dir = up
	}
}

func GeonamesFile(root, cc string) (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(cache, "gears", "bench", "address", "geonames")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	out := filepath.Join(dir, cc+".txt")
	if _, err := os.Stat(out); err == nil {
		return out, nil
	}
	z, err := zip.OpenReader(filepath.Join(root, "data", "postcodes", "sources", cc+".zip"))
	if err != nil {
		return "", err
	}
	defer func() { _ = z.Close() }()
	f, err := z.Open(cc + ".txt")
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	tmp, err := os.CreateTemp(dir, cc)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(tmp, f); err != nil {
		_ = tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	return out, os.Rename(tmp.Name(), out)
}
