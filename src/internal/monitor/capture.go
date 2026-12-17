package monitor

import (
	"encoding/base64"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	Window = "window"
	Camera = "camera"
)

func liveID(id string) bool {
	return id == Window+"-live" || id == Camera+"-live"
}

func (service *Service) session(kind string) *captureSession {
	if service != nil {
		switch kind {
		case Window:
			return &service.window
		case Camera:
			return &service.camera
		}
	}
	return nil
}

type captureSession struct {
	mu         sync.Mutex
	server     *http.Server
	frame      State
	timer      *time.Timer
	generation uint64
	closed     func()
}

func (session *captureSession) snapshot() State {
	if session == nil {
		return State{}
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	return session.frame
}

func (service *Service) Capturing(kind string) bool {
	session := service.session(kind)
	if session == nil {
		return false
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	return session.server != nil
}

func (service *Service) StopCapture(kind string) {
	if session := service.session(kind); session != nil {
		session.stop(nil, 0)
	}
}

func (session *captureSession) stop(expected *http.Server, generation uint64) {
	session.mu.Lock()
	server := session.server
	if server == nil || expected != nil && (server != expected || generation != 0 && generation != session.generation) {
		session.mu.Unlock()
		return
	}
	session.timer.Stop()
	closed := session.closed
	session.closed = nil
	session.server = nil
	session.frame = State{}
	session.mu.Unlock()
	server.Close()
	if closed != nil {
		closed()
	}
}

func (session *captureSession) expire(server *http.Server, timeout time.Duration) {
	if session.timer != nil {
		session.timer.Stop()
	}
	session.generation++
	generation := session.generation
	session.timer = time.AfterFunc(timeout, func() { session.stop(server, generation) })
}

func (service *Service) StartCapture(kind, title string, closed func()) (string, error) {
	session := service.session(kind)
	if session == nil {
		return "", errors.New("invalid capture type")
	}
	service.StopCapture(kind)
	socket, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	host := socket.Addr().String()
	origin := "http://" + host
	path := "/" + Key()
	page := strings.Replace(capturePage, "CAPTURE_KIND", kind, 1)
	server := &http.Server{ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 8 * time.Second, WriteTimeout: 8 * time.Second, MaxHeaderBytes: 8192}
	server.Handler = http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Cache-Control", "no-store")
		writer.Header().Set("Referrer-Policy", "no-referrer")
		writer.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; media-src blob:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'")
		if request.Host != host || request.URL.Path != path {
			http.NotFound(writer, request)
			return
		}
		if request.Method == "GET" {
			if request.URL.RawQuery == "active" {
				writer.WriteHeader(http.StatusNoContent)
				return
			}
			if kind == Camera {
				writer.Header().Set("Permissions-Policy", "camera=(self), microphone=(), display-capture=()")
			} else {
				writer.Header().Set("Permissions-Policy", "camera=(), microphone=(), display-capture=(self)")
			}
			writer.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(writer, page)
			return
		}
		if request.Header.Get("Origin") != origin || request.Method != "POST" {
			http.Error(writer, "forbidden", 403)
			return
		}
		if request.URL.RawQuery == "stop" {
			writer.WriteHeader(204)
			go session.stop(server, 0)
			return
		}
		raw, err := io.ReadAll(io.LimitReader(request.Body, (512<<10)+1))
		if err != nil || len(raw) > 512<<10 || request.Header.Get("Content-Type") != "image/jpeg" {
			http.Error(writer, "invalid frame", 400)
			return
		}
		data := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(raw)
		if _, _, err := imageData(data); err != nil {
			http.Error(writer, "invalid image", 400)
			return
		}
		session.mu.Lock()
		defer session.mu.Unlock()
		if session.server != server {
			http.Error(writer, "expired", 410)
			return
		}
		session.frame = State{ID: kind + "-live", Type: kind, Title: title, Status: "live", Image: data, Revision: Key()[:32], UpdatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
		session.expire(server, 30*time.Second)
		writer.WriteHeader(204)
	})
	session.mu.Lock()
	session.server = server
	session.closed = closed
	session.expire(server, 3*time.Minute)
	session.mu.Unlock()
	go server.Serve(socket)
	return origin + path, nil
}

const capturePage = `<!doctype html><html lang="en"><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ScriptBoard Monitor</title>
<style>
:root{color-scheme:light dark;font:15px system-ui}body{max-width:900px;margin:5vh auto;padding:0 20px}
h1{font-size:24px}button{font:inherit;padding:7px 14px;margin:0 6px 8px 0;border:1px solid #8887;border-radius:8px;background:transparent;color:inherit;cursor:pointer}
button:disabled{opacity:.4;cursor:default}canvas{display:block;max-width:100%;max-height:62vh;touch-action:none;cursor:crosshair}#note{font-weight:600}video{display:none}
</style><h1>ScriptBoard · <span id="title"></span></h1>
<p id="hint"></p><button id="select"></button><button id="reset" disabled></button><button id="start" disabled></button><button id="stop" disabled></button>
<p id="note" role="status"></p><video muted playsinline></video><canvas></canvas>
<script>
const get = id => document.getElementById(id);
const camera = "CAPTURE_KIND" === "camera";
const language = navigator.language.split("-")[0];
const text = (zh,en,ja,ru) => ({zh,en,ja,ru})[language] || en;
get("title").textContent=text("共享窗口","Share a window","ウィンドウを共有","Поделиться окном");
get("hint").textContent=text("请选择窗口，可在预览中拖动框选。开始后每两秒向所有已授权设备共享选区，请保持此页打开。","Choose a window and drag to crop the preview. Start shares the selected area with all authorized devices every two seconds. Keep this page open.","ウィンドウを選び、ドラッグで範囲を指定します。開始すると許可済み端末に2秒ごとに送信します。このページは閉じないでください。","Выберите окно и выделите область. После запуска кадры отправляются всем авторизованным устройствам каждые две секунды. Оставьте страницу открытой.");
get("select").textContent=text("选择窗口","Choose window","ウィンドウを選択","Выбрать окно");
if(camera){
  get("title").textContent=text("共享摄像头","Share camera","カメラを共有","Поделиться камерой");
  get("hint").textContent=text("先在本机预览摄像头，可拖动框选。点击开始共享后，每两秒向所有已授权设备发送选区图片，不采集声音。","Preview locally and drag to crop. Start sharing sends a snapshot to all authorized devices every two seconds. No audio is captured.","ローカルでプレビューし、ドラッグで範囲を選びます。開始後は許可済み端末に2秒ごとに画像を送信します。音声は録音しません。","Проверьте изображение и выделите область. После запуска снимки отправляются всем авторизованным устройствам каждые две секунды без звука.");
  get("select").textContent=text("预览摄像头","Preview camera","カメラをプレビュー","Предпросмотр камеры");
}
document.title="ScriptBoard · "+get("title").textContent;
get("reset").textContent=text("重置选区","Reset crop","範囲をリセット","Сбросить область");
get("start").textContent=text("开始共享","Start sharing","共有を開始","Начать передачу");
get("stop").textContent=text("停止共享","Stop sharing","停止","Остановить");
const video=document.querySelector("video"), preview=document.querySelector("canvas"), frame=document.createElement("canvas");
let stream, anchor, crop, timer, sharing=false, closed=false, width, height;
const watchdog=setInterval(async()=>{
  if(sharing||closed)return;
  try{
    const response=await fetch(location.pathname+"?active");
    if(!response.ok)stop();
  }catch(error){stop()}
},2000);
function stop() {
  if(closed)return;
  closed=true;sharing=false;clearTimeout(timer);clearInterval(watchdog);
  if(stream)stream.getTracks().forEach(track=>track.stop());
  preview.width=frame.width=0;video.srcObject=null;
  document.querySelectorAll("button").forEach(button=>button.disabled=true);
  get("note").textContent=text("共享已结束","Sharing ended","共有を終了しました","Передача завершена");
  navigator.sendBeacon(location.pathname+"?stop","stop");
}
function point(event){
  const rect=preview.getBoundingClientRect();
  return [Math.round(width*Math.max(0,Math.min(1,(event.clientX-rect.left)/rect.width))), Math.round(height*Math.max(0,Math.min(1,(event.clientY-rect.top)/rect.height)))];
}
function draw(){
  if(closed||sharing)return;
  if(video.videoWidth!==width||video.videoHeight!==height){stop();return}
  const context=preview.getContext("2d");
  context.drawImage(video,0,0);
  context.strokeStyle="#27af87";context.lineWidth=4;context.strokeRect(...crop);
  requestAnimationFrame(draw);
}
preview.onpointerdown=event=>{
  if(!stream||sharing||closed)return;
  preview.setPointerCapture(event.pointerId);anchor=point(event);
};
preview.onpointermove=event=>{
  if(!anchor||sharing)return;
  const [left,top]=point(event);
  crop=[Math.min(left,anchor[0]),Math.min(top,anchor[1]),Math.abs(left-anchor[0]),Math.abs(top-anchor[1])];
  get("start").disabled=crop[2]<8||crop[3]<8;
};
preview.onpointerup=preview.onpointercancel=()=>{anchor=null};
get("reset").onclick=()=>{crop=[0,0,width,height];get("start").disabled=false};
get("select").onclick=async()=>{
  get("select").disabled=true;
  try {
    stream=camera
      ? await navigator.mediaDevices.getUserMedia({video:{width:{ideal:1280},height:{ideal:720},frameRate:{ideal:5}},audio:false})
      : await navigator.mediaDevices.getDisplayMedia({video:{displaySurface:"window",frameRate:5},audio:false});
    if(closed){stream.getTracks().forEach(track=>track.stop());return}
    const track=stream.getVideoTracks()[0];
    track.onended=stop;
    video.srcObject=stream;await video.play();
    width=preview.width=video.videoWidth;height=preview.height=video.videoHeight;
    get("select").disabled=true;get("stop").disabled=get("reset").disabled=false;
    get("reset").click();draw();
  } catch(error){if(stream)stop();get("select").disabled=closed;get("note").textContent=error.message}
};
async function upload(){
  if(!sharing)return;
  if(width!==video.videoWidth||height!==video.videoHeight){stop();return}
  const scale=Math.min(1,1024/crop[2],768/crop[3]);
  frame.width=Math.round(crop[2]*scale);frame.height=Math.round(crop[3]*scale);
  frame.getContext("2d").drawImage(video,...crop,0,0,frame.width,frame.height);
  preview.width=frame.width;preview.height=frame.height;preview.getContext("2d").drawImage(frame,0,0);
  try {
    const data=await new Promise(resolve=>frame.toBlob(resolve,"image/jpeg",0.72));
    if(!sharing)return;
    const response=await fetch(location.pathname,{method:"POST",body:data});
    if(!response.ok)throw Error(response.status);
    timer=setTimeout(upload,2000);
  }catch(error){stop()}
}
get("start").onclick=()=>{
  sharing=true;get("start").disabled=get("reset").disabled=true;
  get("note").textContent=text("正在共享","Sharing now","共有中","Идёт передача");
  upload();
};
get("stop").onclick=stop;
window.addEventListener("pagehide",stop);
</script></html>`
