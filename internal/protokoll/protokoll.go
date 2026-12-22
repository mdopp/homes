// Package protokoll is Homes' log. Whoever may read the box's journal reads
// it, so it says what running the house needs and nothing of what people
// keep here: no name, title, search word, message or address of a page.
//
// One rule: what is written in the code is shown, and numbers, times and
// yes or no; a string that came from anywhere else is a short mark, the
// same for the same string (zeichen), unless the code says it is harmless
// (Wort). An error made here (Errorf) follows the same rule, whatever it
// tells the person; anybody else's says its kind. A new line cannot leak by
// forgetting something: only Wort shows more.
package protokoll

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"reflect"
	"strings"
	"syscall"
	"time"
)

// schluessel makes a mark useless to who does not have it; Schluessel sets
// one that lasts, else every start has its own.
var schluessel = func() []byte { b := make([]byte, 32); rand.Read(b); return b }()

// Schluessel makes the marks the same after a restart: geheim is a secret
// of Homes' own that outlives it.
func Schluessel(geheim string) {
	b := sha256.Sum256([]byte("protokoll\n" + geheim))
	schluessel = b[:]
}

// zeichen stands for a string in the log: #1a2b3c4d, always the same for the
// same string, so lines of one thing or one person are found together.
func zeichen(s string) string {
	if s == "" {
		return "–"
	}
	m := hmac.New(sha256.New, schluessel)
	m.Write([]byte(s))
	return fmt.Sprintf("#%x", m.Sum(nil)[:4])
}

type wort string

// Wort shows a string as it is. Only for what the code or the box's
// operator chose (a module, a route, a service, an address or a file of
// the box) or a random id: never for what a person wrote or is called.
func Wort[T ~string](s T) any { return wort(s) }

// Printf is one line in the log, by the rule above.
func Printf(format string, args ...any) { log.Print(text(format, args)) }

// Fatalf is Printf, and Homes ends.
func Fatalf(format string, args ...any) { log.Fatal(text(format, args)) }

// Text is err as the log says it, for a command's own output.
func Text(err error) string { return kurz(err) }

// fehler is an error made here: Error says it whole, the log by the rule.
type fehler struct {
	error
	format string
	args   []any
}

func (f *fehler) Unwrap() error { return f.error }

// Errorf is fmt.Errorf, for an error that is logged as Printf logs.
func Errorf(format string, args ...any) error {
	return &fehler{fmt.Errorf(format, args...), format, args}
}

func text(format string, args []any) string {
	gezeigt := make([]any, len(args))
	for i, a := range args {
		gezeigt[i] = zeig(a)
	}
	return fmt.Sprintf(strings.ReplaceAll(format, "%w", "%v"), gezeigt...)
}

func zeig(a any) any {
	switch v := a.(type) {
	case nil, time.Time, time.Duration:
		return a
	case wort:
		return string(v)
	case error:
		return kurz(v)
	}
	switch v := reflect.ValueOf(a); v.Kind() {
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Float32, reflect.Float64:
		return a
	case reflect.String:
		return zeichen(v.String())
	default:
		return fmt.Sprintf("(%T)", a)
	}
}

// fest are the errors of the standard library whose words are always the same.
var fest = []error{io.EOF, io.ErrUnexpectedEOF, io.ErrClosedPipe, context.Canceled, context.DeadlineExceeded, net.ErrClosed, os.ErrDeadlineExceeded,
	fs.ErrNotExist, fs.ErrExist, fs.ErrPermission, fs.ErrClosed, fs.ErrInvalid, http.ErrUseLastResponse, http.ErrHandlerTimeout, http.ErrNotMultipart, http.ErrMissingFile, http.ErrMissingBoundary}

// kurz is an error's kind: what failed and why, never the path, the address
// or the words it quotes.
func kurz(err error) string {
	switch e := err.(type) {
	case *fehler:
		return text(e.format, e.args)
	case *url.Error:
		return e.Op + dienst(e.URL) + ": " + kurz(e.Err)
	case *net.OpError:
		return e.Op + " " + e.Net + ": " + kurz(e.Err)
	case *net.DNSError:
		return fmt.Sprintf("the name is not found (timeout %v)", e.IsTimeout)
	case *fs.PathError:
		return e.Op + ": " + kurz(e.Err)
	case *os.LinkError:
		return e.Op + ": " + kurz(e.Err)
	case *os.SyscallError:
		return e.Syscall + ": " + kurz(e.Err)
	case syscall.Errno:
		return e.Error()
	case *json.SyntaxError:
		return fmt.Sprintf("no JSON at byte %d", e.Offset)
	case interface{ Unwrap() []error }:
		var alle []string
		for _, x := range e.Unwrap() {
			alle = append(alle, kurz(x))
		}
		return strings.Join(alle, "; ")
	}
	for _, f := range fest {
		if err == f {
			return err.Error()
		}
	}
	art := fmt.Sprintf("%T%s", err, zahlen(err))
	if in := errors.Unwrap(err); in != nil {
		return art + ": " + kurz(in)
	}
	if t, ok := err.(net.Error); ok && t.Timeout() {
		return art + ": timeout"
	}
	return art + " " + zeichen(err.Error())
}

// zahlen are the numbers an error carries in its own fields (an HTTP status).
func zahlen(err error) string {
	v := reflect.Indirect(reflect.ValueOf(err))
	if v.Kind() != reflect.Struct {
		return ""
	}
	out := ""
	for i := range v.NumField() {
		if f := v.Type().Field(i); f.IsExported() && v.Field(i).CanInt() {
			out += fmt.Sprintf(" %s %d", f.Name, v.Field(i).Int())
		}
	}
	return out
}

// dienst is the box's own service an address names, " host:port"; nothing
// for a page on the internet.
func dienst(adresse string) string {
	u, err := url.Parse(adresse)
	if err != nil {
		return ""
	}
	h := u.Hostname()
	ip, err := netip.ParseAddr(h)
	if err == nil && (ip.IsPrivate() || ip.IsLoopback()) || h == "localhost" || strings.HasSuffix(h, ".internal") {
		return " " + u.Host
	}
	return ""
}
