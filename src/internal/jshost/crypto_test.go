package jshost

import (
	"crypto/sha256"
	"encoding/base64"
	"testing"

	"github.com/MoeForge/moejs"
)

func TestCryptoMatchesMIoTPrimitives(t *testing.T) {
	rt := moejs.NewRuntime(moejs.Options{MemoryLimit: 8 << 20})
	if err := InstallCrypto(rt); err != nil {
		t.Fatal(err)
	}
	script, err := moejs.CompileScript("crypto-test.js", `JSON.stringify({
		rc4: crypto.rc4("MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=", '{"data":"hello"}', 'base64', 'utf8', 'base64'),
		sha: crypto.sha256('abc'),
		decSha: crypto.sha256('aGVsbG8=', 'base64', 'base64'),
		randLen: crypto.base64Decode(crypto.randomBytes(16)).length > 0
	})`)
	if err != nil {
		t.Fatal(err)
	}
	val, err := rt.RunScript(script)
	if err != nil {
		t.Fatal(err)
	}
	var got string
	if err := rt.Unmarshal(val, &got); err != nil {
		t.Fatal(err)
	}
	want := `{"rc4":"5WPa0WfQ9M1ooXFZVeGkvQ==","sha":"ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad","decSha":"LPJNul+wow4m6DsqxbninhsWHlwfp0JecwQzYpOLmCQ=","randLen":true}`
	if got != want {
		t.Fatalf("crypto mismatch:\n got %s\nwant %s", got, want)
	}
}

func TestCryptoConcatBase64(t *testing.T) {
	rt := moejs.NewRuntime(moejs.Options{})
	if err := InstallCrypto(rt); err != nil {
		t.Fatal(err)
	}
	sc, err := moejs.CompileScript("concat-test.js", `crypto.sha256(crypto.concatBase64("MTIzNDU2Nzg5MGFiY2RlZg==", "QUJDREVGRw=="), "base64", "base64")`)
	if err != nil {
		t.Fatal(err)
	}
	v, err := rt.RunScript(sc)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(append([]byte("1234567890abcdef"), []byte("ABCDEFG")...))
	want := base64.StdEncoding.EncodeToString(sum[:])
	var got string
	if err := rt.Unmarshal(v, &got); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("got %s want %s", got, want)
	}
}
