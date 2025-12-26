package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

func EnsureDir(dir string) error {
	return os.MkdirAll(dir, 0o755)
}

func WriteJSON(path string, v any) error {
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func ReadJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func NodeDir(dataRoot string, nodeID int) string {
	return filepath.Join(dataRoot, "node_"+itoa(nodeID))
}

func itoa(i int) string {
	// avoid strconv import everywhere
	if i == 0 {
		return "0"
	}
	neg := false
	if i < 0 {
		neg = true
		i = -i
	}
	buf := make([]byte, 0, 12)
	for i > 0 {
		buf = append(buf, byte('0'+i%10))
		i /= 10
	}
	// reverse
	for l, r := 0, len(buf)-1; l < r; l, r = l+1, r-1 {
		buf[l], buf[r] = buf[r], buf[l]
	}
	if neg {
		return "-" + string(buf)
	}
	return string(buf)
}

func MustReadOrInit(path string, v any, initFn func() any) (any, error) {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		x := initFn()
		if err := WriteJSON(path, x); err != nil {
			return nil, err
		}
		return x, nil
	}
	if err := ReadJSON(path, v); err != nil {
		return nil, err
	}
	return v, nil
}
