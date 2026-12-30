package main

import (
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
)
func TestParseLinks(t *testing.T) {
 raw := "https://www.youtube.com/watch?v=example https://www.youtube.com/watch?v=example https://music.youtube.com/watch?v=example https://youtu.be/example https://youtube.com.evil.test/watch https://user@youtube.com/watch https://youtu.be:8443/example https://youtu.be/"
 got, rejected := parseLinks(raw)
 if len(got)!=3 || rejected!=4 { t.Fatalf("got %v, %d rejected",got,rejected) }
}
func TestArgs(t *testing.T) {
 r := request{Format:"mp3",Quality:"192K",Archive:true}
 args := commandArgs(r,"https://youtu.be/example","some folder")
 s:=strings.Join(args," ")
 for _, required:=range []string{"--no-playlist","--no-overwrites","--audio-format mp3","--audio-quality 192K","--download-archive","-- https://youtu.be/example"} {
  if !strings.Contains(s,required){t.Fatalf("missing %q in %q",required,s)}
 }
}
func TestLocalGuard(t *testing.T) {
 a:=&app{host:"127.0.0.1:12345",token:"secret"}
 r:=httptest.NewRequest(http.MethodGet,"http://127.0.0.1:12345/api/status",nil)
 w:=httptest.NewRecorder();a.handler(w,r)
 if w.Code!=403 {t.Fatal("missing token was accepted")}
 w=httptest.NewRecorder();r.Header.Set("X-Session-Token","secret");a.handler(w,r)
 if w.Code!=200 {t.Fatalf("got %d",w.Code)}
 w=httptest.NewRecorder();r.Host="evil.test";a.handler(w,r)
 if w.Code!=403 {t.Fatal("incorrect host was accepted")}
}
