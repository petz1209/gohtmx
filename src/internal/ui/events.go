package ui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf16"
)

type EventType string

const (
	ToastSuccess EventType = "success"
	ToastInfo    EventType = "info"
	ToastError   EventType = "error"
	ToastWarn    EventType = "warn"
	ToastDanger  EventType = "danger"
)

type eventstruct struct {
	Kind EventType `json:"type"`
	Msg  string    `json:"msg"`
}

func Toast(w http.ResponseWriter, event EventType, msg string) {
	//e := eventstruct{Kind: event, Msg: msg}

	e := map[string]map[string]string{
		"show-toast": {"kind": string(event), "msg": msg},
	}
	j, err := json.Marshal(e)
	if err != nil {
		return
	}
	w.Header().Add("HX-Trigger", string(asciiJSON(j)))

}

// asciiJSON escapes every non-ASCII rune as \uXXXX. HTTP header values are
// read as Latin-1 by the browser, so raw UTF-8 would arrive garbled.
func asciiJSON(b []byte) string {
	var sb strings.Builder
	for _, r := range string(b) {
		switch {
		case r < 128:
			sb.WriteRune(r)
		case r > 0xFFFF:
			r1, r2 := utf16.EncodeRune(r)
			fmt.Fprintf(&sb, `\u%04x\u%04x`, r1, r2)
		default:
			fmt.Fprintf(&sb, `\u%04x`, r)
		}
	}
	return sb.String()
}
