package jshost

import (
	"bytes"
	"compress/gzip"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rc4"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"strings"

	"github.com/MoeForge/moejs"
)

const maxCryptoInput = 4 << 20

// InstallCrypto exposes dependency-free byte/text cryptography helpers as the
// global `crypto` object inside moejs sandboxes. Byte buffers are exchanged as
// base64 strings; hash outputs default to hex (or base64 via output="base64").
func InstallCrypto(rt *moejs.Runtime) error {
	decode := func(s string, encoding string) ([]byte, error) {
		if len(s) > maxCryptoInput*2 {
			return nil, errors.New("crypto input too large")
		}
		switch strings.ToLower(strings.TrimSpace(encoding)) {
		case "hex":
			return hex.DecodeString(s)
		case "base64", "":
			b, err := base64.StdEncoding.DecodeString(s)
			if err != nil {
				b, err = base64.RawStdEncoding.DecodeString(strings.TrimRight(s, "="))
			}
			return b, err
		default:
			return []byte(s), nil
		}
	}
	encode := func(b []byte, format string) string {
		if strings.EqualFold(format, "base64") || strings.EqualFold(format, "b64") {
			return base64.StdEncoding.EncodeToString(b)
		}
		return hex.EncodeToString(b)
	}
	argStr := func(r *moejs.Realm, v moejs.Value) (string, error) {
		s, err := r.ToString(v)
		if err != nil {
			return "", err
		}
		return s.GoString(), nil
	}

	rc4Fn := rt.Function("rc4", 2, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
		ks, err := argStr(r, moejs.Arg(args, 0))
		if err != nil {
			return moejs.Undefined(), err
		}
		ps, err := argStr(r, moejs.Arg(args, 1))
		if err != nil {
			return moejs.Undefined(), err
		}
		enc := "base64"
		outEnc := "base64"
		inEnc := "utf8"
		if len(args) > 2 {
			if opt, err := argStr(r, args[2]); err == nil && opt != "" {
				enc = opt
			}
		}
		if len(args) > 3 {
			if opt, err := argStr(r, args[3]); err == nil && opt != "" {
				inEnc = opt
			}
		}
		if len(args) > 4 {
			if opt, err := argStr(r, args[4]); err == nil && opt != "" {
				outEnc = opt
			}
		}
		key, err := decode(ks, enc)
		if err != nil {
			return moejs.Undefined(), err
		}
		var payload []byte
		if strings.EqualFold(inEnc, "utf8") || inEnc == "" {
			payload = []byte(ps)
		} else {
			payload, err = decode(ps, inEnc)
			if err != nil {
				return moejs.Undefined(), err
			}
		}
		if len(key) == 0 || len(key) > 256 {
			return moejs.Undefined(), errors.New("rc4 key must be 1..256 bytes")
		}
		c, err := rc4.NewCipher(key)
		if err != nil {
			return moejs.Undefined(), err
		}
		// Standard MIoT RC4 drops the first 1024 keystream bytes.
		discard := make([]byte, 1024)
		c.XORKeyStream(discard, discard)
		out := make([]byte, len(payload))
		c.XORKeyStream(out, payload)
		return moejs.String(encode(out, outEnc)), nil
	})

	hashFn := func(alg string) moejs.Value {
		return rt.Function(alg, 2, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			msg, err := argStr(r, moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), err
			}
			enc := ""
			if len(args) > 1 {
				enc, _ = argStr(r, args[1])
			}
			data := []byte(msg)
			if strings.EqualFold(enc, "base64") {
				if decoded, err := base64.StdEncoding.DecodeString(msg); err == nil {
					data = decoded
				}
			} else if strings.EqualFold(enc, "hex") {
				if decoded, err := hex.DecodeString(msg); err == nil {
					data = decoded
				}
			}
			outFmt := ""
			if len(args) > 2 {
				outFmt, _ = argStr(r, args[2])
			}
			var sum []byte
			switch strings.ToLower(alg) {
			case "sha1":
				v := sha1.Sum(data)
				sum = v[:]
			case "sha512":
				v := sha512.Sum512(data)
				sum = v[:]
			default:
				v := sha256.Sum256(data)
				sum = v[:]
			}
			return moejs.String(encode(sum, outFmt)), nil
		})
	}

	hmacFn := rt.Function("hmac", 3, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
		alg, err := argStr(r, moejs.Arg(args, 0))
		if err != nil {
			return moejs.Undefined(), err
		}
		keyText, err := argStr(r, moejs.Arg(args, 1))
		if err != nil {
			return moejs.Undefined(), err
		}
		msgText, err := argStr(r, moejs.Arg(args, 2))
		if err != nil {
			return moejs.Undefined(), err
		}
		keyEnc, msgEnc, outFmt := "", "utf8", ""
		if len(args) > 3 {
			keyEnc, _ = argStr(r, args[3])
		}
		if len(args) > 4 {
			msgEnc, _ = argStr(r, args[4])
		}
		if len(args) > 5 {
			outFmt, _ = argStr(r, args[5])
		}
		keyBytes, err := decode(keyText, keyEnc)
		if err != nil {
			return moejs.Undefined(), err
		}
		msgBytes := []byte(msgText)
		if !strings.EqualFold(msgEnc, "utf8") && msgEnc != "" {
			if msgBytes, err = decode(msgText, msgEnc); err != nil {
				return moejs.Undefined(), err
			}
		}
		var mac hashWriter
		switch strings.ToLower(alg) {
		case "sha1":
			mac = hmac.New(sha1.New, keyBytes)
		case "sha512":
			mac = hmac.New(sha512.New, keyBytes)
		default:
			mac = hmac.New(sha256.New, keyBytes)
		}
		_, _ = mac.Write(msgBytes)
		return moejs.String(encode(mac.Sum(nil), outFmt)), nil
	})

	randomFn := rt.Function("randomBytes", 1, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
		n := 16
		if len(args) > 0 && !args[0].IsUndefined() {
			f, err := r.ToNumber(args[0])
			if err == nil {
				n = int(f)
			}
		}
		if n < 1 || n > 1024 {
			return moejs.Undefined(), errors.New("randomBytes length must be 1..1024")
		}
		buf := make([]byte, n)
		if _, err := rand.Read(buf); err != nil {
			return moejs.Undefined(), err
		}
		return moejs.String(base64.StdEncoding.EncodeToString(buf)), nil
	})

	gunzipFn := rt.Function("gunzip", 1, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
		text, err := argStr(r, moejs.Arg(args, 0))
		if err != nil {
			return moejs.Undefined(), err
		}
		compressed, err := base64.StdEncoding.DecodeString(text)
		if err != nil {
			return moejs.Undefined(), err
		}
		zr, err := gzip.NewReader(bytes.NewReader(compressed))
		if err != nil {
			return moejs.Undefined(), err
		}
		defer zr.Close()
		out, err := io.ReadAll(io.LimitReader(zr, maxCryptoInput+1))
		if err != nil {
			return moejs.Undefined(), err
		}
		if len(out) > maxCryptoInput {
			return moejs.Undefined(), errors.New("gunzip output too large")
		}
		return moejs.String(string(out)), nil
	})

	b64Encode := rt.Function("base64Encode", 1, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
		s, err := argStr(r, moejs.Arg(args, 0))
		return moejs.String(base64.StdEncoding.EncodeToString([]byte(s))), err
	})
	b64Decode := rt.Function("base64Decode", 1, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
		s, err := argStr(r, moejs.Arg(args, 0))
		if err != nil {
			return moejs.Undefined(), err
		}
		b, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			return moejs.Undefined(), err
		}
		return moejs.String(string(b)), nil
	})
	concatB64 := rt.Function("concatBase64", 2, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
		var joined []byte
		for i := range args {
			part, err := argStr(r, args[i])
			if err != nil {
				return moejs.Undefined(), err
			}
			b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(part))
			if err != nil {
				return moejs.Undefined(), err
			}
			joined = append(joined, b...)
			if len(joined) > maxCryptoInput {
				return moejs.Undefined(), errors.New("concatBase64 output too large")
			}
		}
		return moejs.String(base64.StdEncoding.EncodeToString(joined)), nil
	})

	obj := map[string]any{
		"sha1":         hashFn("sha1"),
		"sha256":       hashFn("sha256"),
		"sha512":       hashFn("sha512"),
		"hmac":         hmacFn,
		"rc4":          rc4Fn,
		"randomBytes":  randomFn,
		"gunzip":       gunzipFn,
		"base64Encode": b64Encode,
		"base64Decode": b64Decode,
		"concatBase64": concatB64,
	}
	v, err := rt.FromGo(obj)
	if err != nil {
		return err
	}
	return rt.SetGlobal("crypto", v)
}

type hashWriter interface {
	Write(p []byte) (int, error)
	Sum(b []byte) []byte
}
