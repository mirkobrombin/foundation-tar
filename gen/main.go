package main

import (
	"archive/tar"
	"bytes"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

func field(s string) string {
	if s == "" {
		return "-"
	}
	return hex.EncodeToString([]byte(s))
}

type encodeCase struct {
	label string
	h     tar.Header
}

func base(name string, flag byte, size int64) tar.Header {
	return tar.Header{Name: name, Typeflag: flag, Mode: 0o644, Size: size, ModTime: time.Unix(1700000000, 0)}
}

func encodeCases() []encodeCase {
	long := strings.Repeat("d", 60) + "/" + strings.Repeat("e", 60) + "/" + strings.Repeat("f", 40)
	cases := []encodeCase{}
	add := func(label string, h tar.Header) { cases = append(cases, encodeCase{label, h}) }
	h := base("hello.txt", tar.TypeReg, 5)
	h.ModTime = time.Unix(1700000000, 600000000)
	add("rounded-up", h)
	h = base("hello.txt", tar.TypeReg, 5)
	h.ModTime = time.Unix(1700000000, 400000000)
	add("rounded-down", h)
	h = base("a/b/", tar.TypeDir, 0)
	h.Mode = 0o755
	add("directory", h)
	h = base("a/link", tar.TypeSymlink, 0)
	h.Linkname = "../hello.txt"
	h.Mode = 0o777
	add("symlink", h)
	add("non-ascii", base("città/è.txt", tar.TypeReg, 3))
	add("split", base(long, tar.TypeReg, 1))
	add("long-dir", base(long+"/", tar.TypeDir, 0))
	add("unsplittable", base(strings.Repeat("g", 120), tar.TypeReg, 1))
	h = base("l", tar.TypeSymlink, 0)
	h.Linkname = strings.Repeat("t/", 60)
	add("long-link", h)
	h = base("old", tar.TypeReg, 0)
	h.ModTime = time.Unix(-5, 0)
	add("negative-time", h)
	add("huge-size", base("big", tar.TypeReg, 9000000000))
	h = base("owned", tar.TypeReg, 0)
	h.Uid, h.Gid, h.Uname, h.Gname = 3000000, 1000, "someone", "group"
	add("big-uid", h)
	h = base("named", tar.TypeReg, 0)
	h.Uname = strings.Repeat("u", 40)
	add("long-uname", h)
	add("non-ascii-long", base(strings.Repeat("à", 70), tar.TypeReg, 0))
	h = base("modes", tar.TypeReg, 0)
	h.Mode = 1 << 30
	add("big-mode", h)
	h = base("dev", tar.TypeChar, 0)
	h.Devmajor, h.Devminor = 300000000, 7
	add("big-device", h)
	h = base("perms", tar.TypeReg, 0)
	h.Mode = 0o4755 | 0o2000 | 0o1000
	add("set-id", h)
	add("trailing-slash", base("file/", tar.TypeReg, 0))
	add("negative-size", base("neg", tar.TypeReg, -1))
	h = base("a/b/../c/./d", tar.TypeReg, 0)
	h.Uname = "è"
	add("pax-name-cleaned", h)
	return cases
}

func entries(data []byte) []string {
	out := []string{}
	tr := tar.NewReader(bytes.NewReader(data))
	for {
		h, err := tr.Next()
		if err == io.EOF {
			out = append(out, "end")
			return out
		}
		if err != nil {
			out = append(out, "error "+field(err.Error()))
			return out
		}
		content, err := io.ReadAll(tr)
		if err != nil {
			out = append(out, "error "+field(err.Error()))
			return out
		}
		out = append(out, fmt.Sprintf("entry %s %s %d %d %d %d %d %s %s %d %d %d %d %s",
			field(h.Name), field(h.Linkname), h.Typeflag, h.Mode, h.Size, h.Uid, h.Gid,
			field(h.Uname), field(h.Gname), h.ModTime.Unix(), h.ModTime.Nanosecond(),
			h.Devmajor, h.Devminor, field(string(content))))
	}
}

func archive(write func(tw *tar.Writer)) []byte {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	write(tw)
	tw.Close()
	return buf.Bytes()
}

func checksum(b []byte) {
	for i := 148; i < 156; i++ {
		b[i] = ' '
	}
	sum := 0
	for _, c := range b[:512] {
		sum += int(c)
	}
	copy(b[148:], fmt.Sprintf("%06o\x00 ", sum))
}

func decodeCases() map[string][]byte {
	cases := map[string][]byte{}
	simple := archive(func(tw *tar.Writer) {
		h := base("one.txt", tar.TypeReg, 600)
		tw.WriteHeader(&h)
		tw.Write(bytes.Repeat([]byte("abc"), 200))
		h = base("two/", tar.TypeDir, 0)
		tw.WriteHeader(&h)
		h = base("two/link", tar.TypeSymlink, 0)
		h.Linkname = "../one.txt"
		tw.WriteHeader(&h)
	})
	cases["simple"] = simple
	cases["pax"] = archive(func(tw *tar.Writer) {
		h := base("città.txt", tar.TypeReg, 2)
		h.Format = tar.FormatPAX
		h.ModTime = time.Unix(1700000000, 123456789)
		h.AccessTime = time.Unix(1700000001, 5)
		h.PAXRecords = map[string]string{"comment": "hello"}
		tw.WriteHeader(&h)
		tw.Write([]byte("hi"))
	})
	cases["gnu"] = archive(func(tw *tar.Writer) {
		h := base(strings.Repeat("n", 150), tar.TypeSymlink, 0)
		h.Format = tar.FormatGNU
		h.Linkname = strings.Repeat("k", 130)
		h.AccessTime = time.Unix(1600000000, 0)
		tw.WriteHeader(&h)
	})
	cases["global"] = archive(func(tw *tar.Writer) {
		h := tar.Header{Typeflag: tar.TypeXGlobalHeader, PAXRecords: map[string]string{"path": "ignored"}}
		tw.WriteHeader(&h)
		h = base("after", tar.TypeReg, 0)
		tw.WriteHeader(&h)
	})
	cases["truncated"] = simple[:700]
	cases["no-footer"] = simple[:len(simple)-1024]
	cases["half-footer"] = simple[:len(simple)-512]
	cases["cut-padding"] = simple[:512+600]
	cases["cut-header"] = simple[:100]
	bad := append([]byte{}, simple...)
	bad[0] ^= 1
	cases["bad-checksum"] = bad
	zero := append(make([]byte, 512), simple...)
	cases["zero-then-header"] = zero
	v7 := append([]byte{}, simple[:1536]...)
	for i := 257; i < 512; i++ {
		v7[i] = 0
	}
	checksum(v7)
	cases["v7"] = append(v7, make([]byte, 1024)...)
	rega := append([]byte{}, simple...)
	dirAt := 512 + 1024
	rega[dirAt+156] = 0
	checksum(rega[dirAt:])
	cases["rega-directory"] = rega
	octal := append([]byte{}, simple...)
	copy(octal[124:136], "   1130 \x00  ")
	checksum(octal)
	cases["spaced-octal"] = octal
	badnum := append([]byte{}, simple...)
	copy(badnum[124:136], "00000001x30\x00")
	checksum(badnum)
	cases["bad-octal"] = badnum
	binary := append([]byte{}, simple...)
	copy(binary[124:136], []byte{0x80, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0x02, 0x58})
	checksum(binary)
	cases["base256-size"] = binary
	badpax := archive(func(tw *tar.Writer) {
		h := base("città", tar.TypeReg, 0)
		tw.WriteHeader(&h)
	})
	badpax[512+1] = 'x'
	cases["bad-pax-record"] = badpax
	return cases
}

func main() {
	out, err := os.Create("../testdata/go.txt")
	if err != nil {
		panic(err)
	}
	defer out.Close()
	for _, c := range encodeCases() {
		var buf bytes.Buffer
		tw := tar.NewWriter(&buf)
		h := c.h
		err := tw.WriteHeader(&h)
		fmt.Fprintf(out, "encode %s %s %s %d %d %d %d %d %d %d %s %s %d %d ", c.label,
			field(c.h.Name), field(c.h.Linkname), c.h.Typeflag, c.h.Mode, c.h.Size,
			c.h.Uid, c.h.Gid, c.h.ModTime.Unix(), c.h.ModTime.Nanosecond(),
			field(c.h.Uname), field(c.h.Gname), c.h.Devmajor, c.h.Devminor)
		if err != nil {
			fmt.Fprintf(out, "error %s\n", field(err.Error()))
			continue
		}
		fmt.Fprintf(out, "ok %s\n", hex.EncodeToString(buf.Bytes()))
	}
	names := []string{"simple", "pax", "gnu", "global", "truncated", "no-footer", "half-footer",
		"cut-padding", "cut-header", "bad-checksum", "zero-then-header", "v7", "rega-directory",
		"spaced-octal", "bad-octal", "base256-size", "bad-pax-record"}
	cases := decodeCases()
	for _, name := range names {
		fmt.Fprintf(out, "decode %s %s\n", name, hex.EncodeToString(cases[name]))
		for _, line := range entries(cases[name]) {
			fmt.Fprintf(out, "%s\n", line)
		}
	}
}
