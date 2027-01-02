package mcpsvc

import (
	"context"
	"encoding/json"
	"errors"
	"os"

	"scriptboard/src/internal/kubai"
)

func kubaiCatalog(args map[string]any) (string, error) {
	query, _ := args["query"].(string)
	variant, _ := args["variant"].(string)
	category, _ := args["category"].(string)
	entries := kubai.Search(query, variant, category)
	offset, _ := args["offset"].(float64)
	limit, _ := args["limit"].(float64)
	if limit == 0 {
		limit = 30
	}
	start := min(len(entries), max(0, int(offset)))
	end := min(len(entries), start+min(100, max(1, int(limit))))
	raw, err := json.Marshal(map[string]any{"library": "kubai", "total": len(entries), "offset": start, "icons": entries[start:end]})
	return string(raw), err
}

func previewKubai(args map[string]any) (string, error) {
	return previewKubaiCtx(context.Background(), args)
}

func previewKubaiCtx(ctx context.Context, args map[string]any) (string, error) {
	name, _ := args["icon"].(string)
	variant, _ := args["variant"].(string)
	dark, _ := args["dark"].(bool)
	includeImage, _ := args["includeImage"].(bool)
	size, _ := args["size"].(float64)
	if size == 0 {
		size = 72
	}
	if size < 16 || size > 128 {
		return "", errors.New("size must be between 16 and 128")
	}
	file, err := os.CreateTemp("", "scriptboard-kubai-*.gif")
	if err != nil {
		return "", err
	}
	frames, err := kubai.Preview(file, name, variant, int(size), dark)
	if err = errors.Join(err, file.Close()); err != nil {
		os.Remove(file.Name())
		return "", err
	}
	payload := map[string]any{"icon": name, "previewPath": file.Name(), "frames": frames, "size": int(size), "dark": dark}
	if includeImage {
		gifBytes, rErr := os.ReadFile(file.Name())
		if rErr != nil {
			payload["imageIncluded"] = false
			payload["imageWarning"] = rErr.Error()
		} else {
			ok, warn := emitMCPImage(ctx, "image/gif", gifBytes)
			payload["imageIncluded"] = ok
			if warn != "" {
				payload["imageWarning"] = warn
			}
		}
	}
	raw, err := json.Marshal(payload)
	return string(raw), err
}
