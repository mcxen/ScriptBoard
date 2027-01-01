package engine

import (
	"bytes"
	"compress/gzip"
	"crypto/rc4"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

type protoMockCloud struct {
	mu           sync.Mutex
	scanned      bool
	ssecurityB64 string
	deviceStates map[string]map[string]any
}

func rc4Drop(b, key []byte) []byte {
	c, err := rc4.NewCipher(key)
	if err != nil {
		panic(err)
	}
	c.XORKeyStream(make([]byte, 1024), make([]byte, 1024))
	out := make([]byte, len(b))
	c.XORKeyStream(out, b)
	return out
}

func b64ToBytes(t string) []byte {
	b, err := base64.StdEncoding.DecodeString(t)
	if err != nil {
		panic(err)
	}
	return b
}

func sha1B64(raw string) string {
	s := sha1.Sum([]byte(raw))
	return base64.StdEncoding.EncodeToString(s[:])
}

func (m *protoMockCloud) verifySigned(body []byte, uri string) (map[string]any, string, error) {
	vals, err := url.ParseQuery(string(body))
	if err != nil {
		return nil, "", err
	}
	ssec := vals.Get("ssecurity")
	if ssec != m.ssecurityB64 {
		return nil, "", fmt.Errorf("ssecurity mismatch")
	}
	nonce := vals.Get("_nonce")
	comb := append(b64ToBytes(ssec), b64ToBytes(nonce)...)
	sum := sha256.Sum256(comb)
	signedNonce := base64.StdEncoding.EncodeToString(sum[:])
	sig := sha1B64("POST&" + uri + "&data=" + vals.Get("data") + "&rc4_hash__=" + vals.Get("rc4_hash__") + "&" + signedNonce)
	if sig != vals.Get("signature") {
		return nil, "", fmt.Errorf("signature mismatch: got %s want %s", vals.Get("signature"), sig)
	}
	dataJSON := rc4Drop(b64ToBytes(vals.Get("data")), b64ToBytes(signedNonce))
	var dataObj map[string]any
	if err := json.Unmarshal(dataJSON, &dataObj); err != nil {
		return nil, "", fmt.Errorf("decrypted data invalid JSON: %w", err)
	}
	hashExpect := sha1B64("POST&" + uri + "&data=" + string(dataJSON) + "&" + signedNonce)
	if string(rc4Drop(b64ToBytes(vals.Get("rc4_hash__")), b64ToBytes(signedNonce))) != hashExpect {
		return nil, "", fmt.Errorf("rc4_hash__ mismatch")
	}
	return dataObj, nonce, nil
}

func (m *protoMockCloud) encReply(nonce string, payload any, gz bool) string {
	raw, _ := json.Marshal(map[string]any{"code": 0, "result": payload})
	if gz {
		var buf bytes.Buffer
		zw := gzip.NewWriter(&buf)
		zw.Write(raw)
		zw.Close()
		raw = buf.Bytes()
	}
	comb := append(b64ToBytes(m.ssecurityB64), b64ToBytes(nonce)...)
	sum := sha256.Sum256(comb)
	signedNonce := base64.StdEncoding.EncodeToString(sum[:])
	return base64.StdEncoding.EncodeToString(rc4Drop(raw, b64ToBytes(signedNonce)))
}

func (m *protoMockCloud) handler(t *testing.T, origin string) http.Handler {
	specJSON := `{"services":[{"iid":2,"type":"urn:miot-spec-v2:service:light:00007802","properties":[{"iid":1,"type":"urn:miot-spec-v2:property:on:00000001","format":"bool","access":["read","write"]},{"iid":2,"type":"urn:miot-spec-v2:property:brightness:00000002","format":"uint8","access":["read","write"],"value-range":[1,100,1]}]}]}`
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		defer m.mu.Unlock()
		path := r.URL.Path
		switch {
		case path == "/pass/serviceLogin":
			w.Write([]byte(`&&&START&&&{"code":2,"location":"` + origin + `/pass/serviceLogin?sid=mijia&qs=abc&callback=` + url.QueryEscape(origin+"/sts") + `"}`))
		case path == "/longPolling/loginUrl":
			w.Write([]byte(`&&&START&&&{"code":0,"loginUrl":"` + origin + `/qr/abc123","qr":"` + origin + `/qr.png","lp":"` + origin + `/longPolling/lp123"}`))
		case path == "/longPolling/lp123":
			if !m.scanned {
				w.Write([]byte("timeout"))
				return
			}
			w.Write([]byte(`{"code":0,"userId":"998877","cUserId":"cu9988","ssecurity":"` + m.ssecurityB64 + `","passToken":"pt-123","location":"` + origin + `/sts?token=xyz"}`))
		case path == "/sts":
			w.Header().Set("Location", origin+"/app/ok")
			w.Header().Add("Set-Cookie", "serviceToken=st-secret-7788; Path=/; HttpOnly")
			w.Header().Add("Set-Cookie", "userId=998877; Path=/")
			w.WriteHeader(302)
		case path == "/app/ok":
			w.Header().Add("Set-Cookie", "serviceToken=st-secret-7788; Path=/")
			w.Header().Add("Set-Cookie", "cUserId=cu9988; Path=/")
			w.Write([]byte("ok"))
		case strings.HasPrefix(path, "/app/"):
			if !strings.Contains(r.Header.Get("Cookie"), "serviceToken=st-secret-7788") {
				t.Errorf("missing serviceToken cookie: %s", r.Header.Get("Cookie"))
			}
			bodyBytes, _ := io.ReadAll(r.Body)
			dataObj, nonce, err := m.verifySigned(bodyBytes, strings.TrimPrefix(path, "/app"))
			if err != nil {
				t.Errorf("verify failed: %v", err)
			}
			uri := strings.TrimPrefix(path, "/app")
			var payload any
			switch uri {
			case "/v2/homeroom/gethome_merged":
				payload = map[string]any{"homelist": []any{map[string]any{"id": "H100", "uid": 998877, "name": "测试之家"}}}
			case "/home/home_device_list":
				payload = map[string]any{"device_info": []any{map[string]any{"did": "1001", "name": "客厅吸顶灯", "model": "yeelink.light.ceiling1", "spec_type": "spec1", "isOnline": true}}, "has_more": false}
			case "/miotspec/prop/get":
				params := dataObj["params"].([]any)
				res := []any{}
				for _, pRaw := range params {
					p := pRaw.(map[string]any)
					did := p["did"].(string)
					key := fmt.Sprintf("%v_%v", int(p["siid"].(float64)), int(p["piid"].(float64)))
					res = append(res, map[string]any{"did": did, "siid": p["siid"], "piid": p["piid"], "code": 0, "value": m.deviceStates[did][key]})
				}
				payload = res
			case "/miotspec/prop/set":
				params := dataObj["params"].([]any)
				res := []any{}
				for _, pRaw := range params {
					p := pRaw.(map[string]any)
					did := p["did"].(string)
					key := fmt.Sprintf("%v_%v", int(p["siid"].(float64)), int(p["piid"].(float64)))
					m.deviceStates[did][key] = p["value"]
					res = append(res, map[string]any{"did": did, "siid": p["siid"], "piid": p["piid"], "code": 0})
				}
				payload = res
			}
			w.Write([]byte(m.encReply(nonce, payload, true)))
		case path == "/miot-spec-v2/instance":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(specJSON))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
	})
}

type testKVBackend struct {
	mu sync.Mutex
	m  map[string]string
}

func (m *testKVBackend) Get(id, k string) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.m[id+"|"+k]
	return v, ok
}
func (m *testKVBackend) Set(id, k, v string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.m == nil {
		m.m = map[string]string{}
	}
	m.m[id+"|"+k] = v
	return nil
}
func (m *testKVBackend) Delete(id, k string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.m, id+"|"+k)
	return nil
}

// Verifies pure-JS encrypted protocol client (QR login -> cookie jar -> signed RC4+gzip
// requests -> property writes) using generic host crypto + kv + custom sources.
func TestCustomSourceEncryptedProtocolClosedLoop(t *testing.T) {
	mem := &testKVBackend{}
	SetDefaultStorageBackend(mem)
	defer SetDefaultStorageBackend(nil)

	ssecRaw := bytes.Repeat([]byte("K"), 32)
	cloud := &protoMockCloud{ssecurityB64: base64.StdEncoding.EncodeToString(ssecRaw), deviceStates: map[string]map[string]any{"1001": {"2_1": false, "2_2": float64(40)}}}
	var srv *httptest.Server
	srv = httptest.NewServer(cloud.handler(t, ""))
	defer srv.Close()
	srv.Config.Handler = cloud.handler(t, srv.URL)
	client := srv.Client()

	src := `
export function meta() { return { name: "proto", sources: { flow: { fetch: "runFlow" } } }; }
const BASE = "` + srv.URL + `";
let session = {};
function load() { if (!session.loaded) { session = kv.getJSON("sess", { loaded: true }) || { loaded: true }; } }
function save() { kv.set("sess", JSON.stringify(session)); }
function b2h(bs) { let o = ""; for (let i = 0; i < bs.length; i++) o += bs.charCodeAt(i).toString(16).padStart(2, "0"); return o; }
function h2b(hex) { let s = ""; for (let i = 0; i < hex.length; i += 2) s += String.fromCharCode(parseInt(hex.slice(i, i + 2), 16)); return s; }
function b64OfHex(hex) {
  const abc = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";
  const bytes = []; for (let i = 0; i < hex.length; i += 2) bytes.push(parseInt(hex.slice(i, i + 2), 16));
  let out = "";
  for (let i = 0; i < bytes.length; i += 3) {
    const b0 = bytes[i], b1 = i+1 < bytes.length ? bytes[i+1] : 0, b2 = i+2 < bytes.length ? bytes[i+2] : 0;
    out += abc[b0>>2] + abc[((b0&3)<<4)|(b1>>4)] + (i+1<bytes.length ? abc[((b1&15)<<2)|(b2>>6)] : "=") + (i+2<bytes.length ? abc[b2&63] : "=");
  }
  return out;
}
function nonce() { return b64OfHex(crypto.sha256(crypto.randomBytes(8), "base64", "hex").slice(0, 16) + "00000001"); }
function b64(str) {
  const abc = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";
  let out = "";
  for (let i = 0; i < str.length; i += 3) {
    const b0 = str.charCodeAt(i) & 255, b1 = i+1 < str.length ? str.charCodeAt(i+1)&255 : 0, b2 = i+2 < str.length ? str.charCodeAt(i+2)&255 : 0;
    out += abc[b0>>2] + abc[((b0&3)<<4)|(b1>>4)] + (i+1<str.length ? abc[((b1&15)<<2)|(b2>>6)] : "=") + (i+2<str.length ? abc[b2&63] : "=");
  }
  return out;
}
function signedNonce(sn, nn) { return crypto.sha256(crypto.concatBase64(sn, nn), "base64", "base64"); }
function sig(uri, obj, sn) { const p = ["POST", uri]; for (const k of Object.keys(obj)) p.push(k + "=" + obj[k]); p.push(sn); return crypto.sha1(p.join("&"), "utf8", "base64"); }
async function callAPI(uri, bodyObj) {
  load();
  const nn = nonce(), sn = signedNonce(session.ssecurity, nn);
  const params = { data: JSON.stringify(bodyObj) };
  params.rc4_hash__ = sig(uri, params, sn);
  for (const k of Object.keys(params)) params[k] = crypto.rc4(sn, params[k], "base64", "utf8", "base64");
  params.signature = sig(uri, params, sn);
  params.ssecurity = session.ssecurity; params._nonce = nn;
  const form = Object.keys(params).map(k => encodeURIComponent(k) + "=" + encodeURIComponent(params[k])).join("&");
  const r = await fetch(BASE + "/app" + uri, { method: "POST", headers: { "Content-Type": "application/x-www-form-urlencoded", Cookie: "serviceToken=" + session.serviceToken }, body: form, redirect: "manual" });
  const txt = await r.text();
  const res = JSON.parse(txt.startsWith("{") ? txt : crypto.gunzip(bytesB64OfHex(crypto.rc4(sn, txt.trim(), "base64", "base64", "hex"))));
  if (res.code !== 0) throw new Error("api code " + res.code);
  return res.result;
}
function bytesB64OfHex(hex) {
  let bs = ""; for (let i = 0; i < hex.length; i += 2) bs += String.fromCharCode(parseInt(hex.slice(i, i + 2), 16));
  return b64OfHex(hex);
}
export async function runFlow() {
  load();
  if (!session.serviceToken) {
    const qr = await fetch(BASE + "/pass/serviceLogin?_json=true&sid=mijia", { redirect: "manual" }).then(r => r.text());
    const loc = JSON.parse(qr.replace("&&&START&&&", "")).location;
    const q = await fetch(loc.split("?")[1] ? BASE + "/longPolling/loginUrl?sid=mijia" : BASE, { redirect: "manual" }).then(r => r.text());
    const lp = BASE + "/longPolling/lp123";
    return { stage: "qr", hasQR: Boolean(loc), qOk: q.includes("lp123"), lp };
  }
  return { stage: "authed" };
}
export async function poll() {
  load();
  const r = await fetch(BASE + "/longPolling/lp123", { redirect: "manual" });
  const body = await r.text();
  if (body === "timeout") return { status: "waiting" };
  const data = JSON.parse(body);
  session.ssecurity = data.ssecurity;
  session.userId = String(data.userId);
  session.passToken = data.passToken;
  save();
  // follow location chain manually collecting cookies
  const jar = {};
  let cur = data.location;
  for (let hop = 0; hop < 4; hop++) {
    const resp = await fetch(cur, { headers: { Cookie: "serviceToken=" }, redirect: "manual" });
    if (typeof resp.headers.getSetCookie === "function") {
      for (const c of resp.headers.getSetCookie()) {
        const kvPair = c.split(";")[0]; const eq = kvPair.indexOf("=");
        if (eq > 0) jar[kvPair.slice(0, eq)] = kvPair.slice(eq + 1);
      }
    }
    const l = resp.headers.get("location");
    if (l && resp.status >= 300 && resp.status < 400) { cur = l; continue; }
    break;
  }
  if (jar.serviceToken) session.serviceToken = jar.serviceToken;
  save();
  return { status: session.serviceToken ? "success" : "failed" };
}
export async function control() {
  const homes = await callAPI("/v2/homeroom/gethome_merged", { limit: 300 });
  await callAPI("/miotspec/prop/set", { params: [{ did: "1001", siid: 2, piid: 1, value: true }] });
  const props = await callAPI("/miotspec/prop/get", { params: [{ did: "1001", siid: 2, piid: 1 }], datasource: 1 });
  return { homes: homes.homelist.length, on: props[0].value };
}
`
	compiled, err := CompileLang("proto-test.js", src, "zh")
	if err != nil {
		t.Fatal(err)
	}
	s := compiled.BindScriptID("proto-script")
	ctx := t.Context()
	invoke := func(fn string) map[string]any {
		raw, err := s.InvokeCustomSource(ctx, fn, map[string]any{}, nil, time.Now(), "zh", client)
		if err != nil {
			t.Fatalf("%s: %v", fn, err)
		}
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	r1 := invoke("runFlow")
	if r1["stage"] != "qr" {
		t.Fatalf("unexpected stage: %#v", r1)
	}
	if r := invoke("poll"); r["status"] != "waiting" {
		t.Fatalf("expected waiting: %#v", r)
	}
	cloud.mu.Lock()
	cloud.scanned = true
	cloud.mu.Unlock()
	if r := invoke("poll"); r["status"] != "success" {
		t.Fatalf("expected success after scan: %#v", r)
	}
	r3 := invoke("control")
	if r3["homes"].(float64) != 1 || r3["on"] != true {
		t.Fatalf("control failed: %#v", r3)
	}
	// Different store script ID must NOT see this session
	sOther := compiled.BindScriptID("other-script")
	rawOther, err := sOther.InvokeCustomSource(ctx, "runFlow", map[string]any{}, nil, time.Now(), "zh", client)
	if err != nil || strings.Contains(string(rawOther), `"stage":"authed"`) {
		t.Fatalf("kv namespace leaked across script IDs: %s err=%v", rawOther, err)
	}
}
