// Command release builds spectre for every system Go can reach and packs the
// results, with checksums, into the folder dist. It needs nothing but Go:
//
//	go run ./tools/release                     everything
//	go run ./tools/release -list               the names of the systems
//	go run ./tools/release linux/arm64 …       only these
package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/app"
)

// The systems a plain Go toolchain can build for without a C compiler.
var targets = strings.Fields(`
	darwin/arm64 darwin/amd64
	linux/amd64 linux/arm64 linux/arm linux/386 linux/riscv64 linux/loong64 linux/ppc64le linux/ppc64 linux/s390x
	linux/mips linux/mipsle linux/mips64 linux/mips64le
	windows/amd64 windows/arm64 windows/386
	android/arm64
	freebsd/amd64 freebsd/arm64 freebsd/386 freebsd/arm
	openbsd/amd64 openbsd/arm64 openbsd/386 openbsd/arm openbsd/ppc64 openbsd/riscv64
	netbsd/amd64 netbsd/arm64 netbsd/386 netbsd/arm
	dragonfly/amd64 solaris/amd64 illumos/amd64 aix/ppc64
	plan9/amd64 plan9/386 plan9/arm
	wasip1/wasm`)

// For the systems most people have, the program is also published on its own. The
// names follow uname, so that one line fetches the right one:
//
//	curl -fLo spectre https://…/releases/latest/download/spectre-$(uname -s)-$(uname -m)
var alone = map[string]string{
	"darwin/arm64":  "spectre-Darwin-arm64",
	"darwin/amd64":  "spectre-Darwin-x86_64",
	"linux/amd64":   "spectre-Linux-x86_64",
	"linux/arm64":   "spectre-Linux-aarch64",
	"linux/arm":     "spectre-Linux-armv7l",
	"linux/386":     "spectre-Linux-i686",
	"linux/riscv64": "spectre-Linux-riscv64",
	"windows/amd64": "spectre-Windows-x86_64.exe",
	"windows/arm64": "spectre-Windows-arm64.exe",
}

const module = "github.com/Demon-SrinivasanV/Spectre-Graphics/v2"

func main() {
	version := flag.String("version", app.Version, "version to print in the program and in the file names")
	out := flag.String("out", "dist", "folder for the results")
	jobs := flag.Int("jobs", max(1, min(4, runtime.NumCPU()/2)), "how many to build at a time")
	list := flag.Bool("list", false, "print the names of the systems and stop")
	flag.Parse()
	if *list {
		fmt.Println(strings.Join(targets, "\n"))
		return
	}
	want := flag.Args()
	if len(want) == 0 {
		want = targets
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		fail(err)
	}
	ch := make(chan string)
	var wg sync.WaitGroup
	var mu sync.Mutex
	sums, bad := []string{}, 0
	for i := 0; i < *jobs; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for t := range ch {
				began := time.Now()
				made, err := release(t, *version, *out)
				mu.Lock()
				if err != nil {
					bad++
					fmt.Printf("FAILED %s: %v\n", t, err)
				} else {
					sums = append(sums, made...)
					fmt.Printf("%-16s %d files %5.1f s\n", t, len(made), time.Since(began).Seconds())
				}
				mu.Unlock()
			}
		}()
	}
	for _, t := range want {
		ch <- t
	}
	close(ch)
	wg.Wait()
	sort.Slice(sums, func(i, j int) bool { return sums[i][66:] < sums[j][66:] })
	if err := os.WriteFile(filepath.Join(*out, "SHA256SUMS"), []byte(strings.Join(sums, "\n")+"\n"), 0o644); err != nil {
		fail(err)
	}
	if bad > 0 {
		os.Exit(1)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "release:", err)
	os.Exit(1)
}

// release builds and packs one system. It returns a line with the checksum and
// the name of every file it wrote.
func release(target, version, out string) (made []string, err error) {
	system, arch, ok := strings.Cut(target, "/")
	if !ok {
		return nil, fmt.Errorf("a system looks like linux/amd64")
	}
	tmp, err := os.MkdirTemp("", "spectre-release")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	program := "spectre"
	switch system {
	case "windows":
		program += ".exe"
	case "wasip1":
		program += ".wasm"
	}
	bin := filepath.Join(tmp, program)
	c := exec.Command("go", "build", "-trimpath", "-ldflags", "-s -w -X "+module+"/internal/app.Version="+version, "-o", bin, "./cmd/spectre")
	c.Env = append(os.Environ(), "GOOS="+system, "GOARCH="+arch, "CGO_ENABLED=0")
	if b, err := c.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("%v\n%s", err, b)
	}
	type file struct {
		name string
		mode int64
		data []byte
	}
	var files []file
	for _, f := range [][2]string{{bin, program}, {"README.md", "README.md"}, {"LICENSE", "LICENSE"}, {"assets/CREDITS.md", "CREDITS.md"}} {
		b, err := os.ReadFile(f[0])
		if err != nil {
			return nil, err
		}
		mode := int64(0o644)
		if f[1] == program {
			mode = 0o755
		}
		files = append(files, file{f[1], mode, b})
	}
	write := func(name string, b []byte, mode os.FileMode) error {
		made = append(made, fmt.Sprintf("%x  %s", sha256.Sum256(b), name))
		return os.WriteFile(filepath.Join(out, name), b, mode)
	}
	if name := alone[target]; name != "" {
		if err := write(name, files[0].data, 0o755); err != nil {
			return nil, err
		}
	}
	when := time.Now()
	if n, err := strconv.ParseInt(os.Getenv("SOURCE_DATE_EPOCH"), 10, 64); err == nil {
		when = time.Unix(n, 0)
	}
	dir := "spectre-" + version + "-" + system + "-" + arch
	var b bytes.Buffer
	name := dir + ".tar.gz"
	if system == "windows" {
		name = dir + ".zip"
		z := zip.NewWriter(&b)
		for _, f := range files {
			h := &zip.FileHeader{Name: dir + "/" + f.name, Method: zip.Deflate, Modified: when.UTC()}
			h.SetMode(os.FileMode(f.mode))
			w, err := z.CreateHeader(h)
			if err != nil {
				return nil, err
			}
			if _, err := w.Write(f.data); err != nil {
				return nil, err
			}
		}
		if err := z.Close(); err != nil {
			return nil, err
		}
	} else {
		g, _ := gzip.NewWriterLevel(&b, gzip.BestCompression)
		t := tar.NewWriter(g)
		for _, f := range files {
			if err := t.WriteHeader(&tar.Header{Name: dir + "/" + f.name, Mode: f.mode, Size: int64(len(f.data)), ModTime: when.Truncate(time.Second)}); err != nil {
				return nil, err
			}
			if _, err := io.Copy(t, bytes.NewReader(f.data)); err != nil {
				return nil, err
			}
		}
		if err := t.Close(); err != nil {
			return nil, err
		}
		if err := g.Close(); err != nil {
			return nil, err
		}
	}
	return made, write(name, b.Bytes(), 0o644)
}
