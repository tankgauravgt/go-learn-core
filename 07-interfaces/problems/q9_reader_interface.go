package problems

import "io"

type StringReader struct {
    s   string
    pos int
}

func NewStringReader(s string) *StringReader {
    return &StringReader{s: s, pos: 0}
}

func (r *StringReader) Read(p []byte) (int, error) {
    if r.pos >= len(r.s) {
        return 0, io.EOF
    }
    n := copy(p, r.s[r.pos:])
    r.pos += n
    if r.pos >= len(r.s) {
        return n, io.EOF
    }
    return n, nil
}
