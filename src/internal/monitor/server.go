package monitor

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Enabled   bool   `json:"enabled"`
	Name      string `json:"name"`
	Port      int    `json:"port"`
	LAN       bool   `json:"lan"`
	Advertise bool   `json:"advertise"`
	PublicURL string `json:"publicURL,omitempty"`
	ReadKey   string `json:"readKey"`
	WriteKey  string `json:"writeKey,omitempty"`
}

func (folder Folder) Config() (Config, error) {
	var config Config
	err := readJSON(filepath.Join(string(folder), "server.json"), &config, maxCommand)
	if errors.Is(err, os.ErrNotExist) {
		name, _ := os.Hostname()
		return Config{Name: name, Port: DefaultPort}, nil
	}
	return config, err
}

func (folder Folder) SaveConfig(config Config) error {
	if err := config.validate(); config.Enabled && err != nil {
		return err
	}
	return writeJSON(filepath.Join(string(folder), "server.json"), config, maxCommand)
}

func (config Config) validate() error {
	if config.PublicURL != "" {
		if _, err := Address(config.PublicURL); err != nil || !strings.HasPrefix(config.PublicURL, "https://") {
			return errors.New("expected HTTPS public address")
		}
	}
	if config.Port < 1 || config.Port > 65535 || len(config.Name) > 128 || strings.TrimSpace(config.Name) == "" {
		return errors.New("invalid device name or port")
	}
	if len(config.ReadKey) < 24 || config.WriteKey != "" && (len(config.WriteKey) < 24 || config.WriteKey == config.ReadKey) {
		return errors.New("use separate monitor keys of at least 24 characters")
	}
	return nil
}

type Service struct {
	server    *http.Server
	discovery *net.UDPConn
	window    captureSession
	camera    captureSession
}

func (service *Service) Close() {
	if service == nil {
		return
	}
	if service.discovery != nil {
		service.discovery.Close()
	}
	service.StopCapture(Window)
	service.StopCapture(Camera)
	service.server.Close()
}

func (folder Folder) Start(config Config) (*Service, error) {
	if !config.Enabled {
		return nil, nil
	}
	if err := config.validate(); err != nil {
		return nil, err
	}
	host := "127.0.0.1"
	if config.LAN {
		host = "0.0.0.0"
	}
	listener, err := net.Listen("tcp4", net.JoinHostPort(host, strconv.Itoa(config.Port)))
	if err != nil {
		return nil, err
	}
	service := &Service{}
	service.server = &http.Server{
		Handler: folder.handler(config, service), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192,
	}
	if config.LAN && config.Advertise {
		service.discovery, err = advertise(config)
		if err != nil {
			listener.Close()
			return nil, err
		}
	}
	go service.server.Serve(listener)
	return service, nil
}

func (folder Folder) Handler(config Config) http.Handler {
	return folder.handler(config, nil)
}

func (folder Folder) handler(config Config, service *Service) http.Handler {
	slots := make(chan struct{}, 8)
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Cache-Control", "no-store")
		writer.Header().Set("X-Content-Type-Options", "nosniff")
		host, _, _ := net.SplitHostPort(request.RemoteAddr)
		ip := net.ParseIP(host)
		if !ip.IsLoopback() && (!config.LAN || !ip.IsPrivate()) {
			http.Error(writer, "private network required", http.StatusForbidden)
			return
		}
		match := func(key string) bool {
			return len(key) >= 24 && subtle.ConstantTimeCompare([]byte(request.Header.Get("Authorization")), []byte("Bearer "+key)) == 1
		}
		writable := match(config.WriteKey) && config.WriteKey != config.ReadKey
		if !writable && !match(config.ReadKey) {
			http.Error(writer, "unauthorized", http.StatusUnauthorized)
			return
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			http.Error(writer, "busy", http.StatusTooManyRequests)
			return
		}
		send := func(value any) {
			writer.Header().Set("Content-Type", "application/json")
			json.NewEncoder(writer).Encode(value)
		}
		path := strings.TrimSuffix(request.URL.Path, "/")
		if path == "/monitor" && request.Method == http.MethodGet {
			catalog, err := folder.List(config.Name)
			if err != nil {
				http.Error(writer, "catalog unavailable", 503)
				return
			}
			for _, kind := range []string{Window, Camera} {
				if frame := service.session(kind).snapshot(); frame.ID != "" {
					catalog.Monitors = append([]State{frame.summary()}, catalog.Monitors[:min(len(catalog.Monitors), maxShares-1)]...)
				}
			}
			send(catalog)
			return
		}
		tail, ok := strings.CutPrefix(path, "/monitor/")
		id, operation, _ := strings.Cut(tail, "/")
		if !ok || !validID.MatchString(id) {
			http.NotFound(writer, request)
			return
		}
		if request.Method == http.MethodGet {
			var state State
			var err error
			if liveID(id) {
				state = service.session(strings.TrimSuffix(id, "-live")).snapshot()
				if state.ID == "" {
					http.NotFound(writer, request)
					return
				}
			} else {
				state, err = folder.Read(id)
			}
			if err != nil {
				http.Error(writer, "monitor unavailable", 404)
				return
			}
			state.Writable = writable && !liveID(id)
			switch operation {
			case "":
				send(state)
			case "logs":
				send(state.Logs)
			case "image":
				data, contentType, err := imageData(state.Image)
				if err != nil {
					http.NotFound(writer, request)
					return
				}
				writer.Header().Set("Content-Type", contentType)
				writer.Write(data)
			default:
				http.NotFound(writer, request)
			}
			return
		}
		if !writable || liveID(id) {
			http.Error(writer, "read only", 403)
			return
		}
		if !(request.Method == http.MethodPost && operation == "action" || request.Method == http.MethodPatch && operation == "params") {
			http.Error(writer, "unsupported operation", 405)
			return
		}
		var command Command
		if decode(request.Body, &command, maxCommand) != nil || (operation == "action") != (command.Action != "") {
			http.Error(writer, "invalid command", 400)
			return
		}
		reply, err := folder.Submit(id, command)
		if err != nil {
			http.Error(writer, "stale, invalid or pending request", 409)
			return
		}
		send(reply)
	})
}
