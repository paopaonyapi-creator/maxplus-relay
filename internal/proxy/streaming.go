package proxy

import (
	"io"
	"net/http"
)

func streamFlush(src io.Reader, w http.ResponseWriter) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		io.Copy(w, src)
		return
	}

	buf := make([]byte, 32*1024)
	for {
		n, readErr := src.Read(buf)
		if n > 0 {
			if _, writeErr := w.Write(buf[:n]); writeErr != nil {
				return
			}
			flusher.Flush()
		}
		if readErr != nil {
			return
		}
	}
}
