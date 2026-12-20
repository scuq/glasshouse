package journal

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"testing"
)

func TestEncode(t *testing.T) {
	got := Encode(PriInfo, "a connect", map[string]string{"GLASSHOUSE_ZONE": "app", "GLASSHOUSE_COMM": "curl"})
	want := "PRIORITY=6\nMESSAGE=a connect\nSYSLOG_IDENTIFIER=glasshouse-hub\nGLASSHOUSE_COMM=curl\nGLASSHOUSE_ZONE=app\n"
	if string(got) != want {
		t.Fatalf("Encode =\n%q\nwant\n%q", got, want)
	}
}

func TestEncodeNewline(t *testing.T) {
	got := Encode(PriErr, "two\nlines", nil)
	var want bytes.Buffer
	want.WriteString("PRIORITY=3\nMESSAGE\n")
	_ = binary.Write(&want, binary.LittleEndian, uint64(9))
	want.WriteString("two\nlines\nSYSLOG_IDENTIFIER=glasshouse-hub\n")
	if !bytes.Equal(got, want.Bytes()) {
		t.Fatalf("Encode =\n%q\nwant\n%q", got, want.Bytes())
	}
}

func TestFallback(t *testing.T) {
	var b bytes.Buffer
	w := &Writer{fallback: &b}
	if err := w.Send(PriNotice, "start", map[string]string{"GLASSHOUSE_MODE": "observe"}); err != nil {
		t.Fatal(err)
	}
	var rec map[string]string
	if err := json.Unmarshal(b.Bytes(), &rec); err != nil {
		t.Fatal(err)
	}
	if rec["MESSAGE"] != "start" || rec["GLASSHOUSE_MODE"] != "observe" || rec["PRIORITY"] != "5" {
		t.Fatalf("record = %v", rec)
	}
}
