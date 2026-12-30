package main

import (
 "bufio"
 "context"
 "crypto/rand"
 "crypto/subtle"
 _ "embed"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "log"
 "net"
 "net/http"
 "net/url"
 "os"
 "os/exec"
 "os/signal"
 "path/filepath"
 "runtime"
 "strings"
 "sync"
 "time"
)

//go:embed index.html
var page string

type request struct {
 Links string `json:"links"`
 Folder string `json:"folder"`
 Format string `json:"format"`
 Quality string `json:"quality"`
 Playlist bool `json:"playlist"`
 Archive bool `json:"archive"`
 Consent bool `json:"consent"`
}
type state struct {
 Busy bool `json:"busy"`
 Done int `json:"done"`
 Total int `json:"total"`
 Success int `json:"success"`
 Failed int `json:"failed"`
 Message string `json:"message"`
 Folder string `json:"folder"`
 Log []string `json:"log"`
}
type app struct {
 mu sync.Mutex
 status state
 cancel context.CancelFunc
 finished chan struct{}
 token, host, downloader string
 quit chan struct{}
 quitOnce sync.Once
}

var hosts = map[string]bool{"youtube.com":true,"www.youtube.com":true,"m.youtube.com":true,"music.youtube.com":true,"youtu.be":true,"www.youtu.be":true}
var qualities = map[string]bool{"64K":true,"96K":true,"128K":true,"192K":true,"256K":true,"320K":true}
func parseLinks(raw string) ([]string, int) {
 var links []string
 seen := map[string]bool{}
 rejected := 0
 for _, arg := range strings.Fields(raw) {
  v := strings.Trim(arg, "<>\"',;")
  u, err := url.Parse(v)
  if err != nil || u.Scheme != "https" || u.User != nil || !hosts[strings.ToLower(u.Hostname())] || (u.Port() != "" && u.Port() != "443") || u.Path == "" || u.Path == "/" {
   rejected++
   continue
  }
  if !seen[v] { seen[v] = true; links = append(links, v) }
 }
 return links, rejected
}
func commandArgs(r request, link, folder string) []string {
 args := []string{"--ignore-config","--no-colors","--newline","--no-simulate","--windows-filenames","--trim-filenames","160","--no-overwrites"}
 if r.Playlist { args = append(args,"--no-abort-on-error","--yes-playlist") } else { args = append(args,"--abort-on-error","--no-playlist") }
 args = append(args, "-f","bestaudio/best","-x","--audio-format",r.Format,"--audio-quality",r.Quality,"--embed-metadata","-P",folder,"-o","%(title)s [%(id)s].%(ext)s")
 if r.Archive { args = append(args,"--download-archive",filepath.Join(folder,".downloaded_"+r.Format+".txt")) }
 if _, err := exec.LookPath("deno"); err != nil { if _, err := exec.LookPath("node"); err == nil { args = append(args,"--js-runtimes","node") } }
 return append(args,"--",link)
}
func (a *app) appendLog(line string) {
 a.mu.Lock(); defer a.mu.Unlock()
 a.status.Log = append(a.status.Log,line)
 if len(a.status.Log)>500 { a.status.Log = append([]string(nil), a.status.Log[len(a.status.Log)-500:]...) }
}
func (a *app) snapshot() state {
 a.mu.Lock(); defer a.mu.Unlock()
 s := a.status
 s.Log = append([]string{},s.Log...)
 return s
}
func (a *app) start(r request) error {
 if !r.Consent { return errors.New("Confirm that you have permission to download the material.") }
 if r.Format != "mp3" && r.Format != "m4a" { return errors.New("Choose MP3 or M4A.") }
 if !qualities[r.Quality] { return errors.New("Invalid audio quality.") }
 links, rejected := parseLinks(r.Links)
 if len(links)==0 { return errors.New("Paste at least one valid HTTPS YouTube link.") }
 if len(links)>1000 { return errors.New("A batch can contain up to 1,000 links.") }
 folder := strings.TrimSpace(r.Folder)
 if folder=="" { return errors.New("Choose a destination folder.") }
 if folder=="~" || strings.HasPrefix(folder,"~/") {
  home, err := os.UserHomeDir(); if err != nil { return err }
  folder = filepath.Join(home,strings.TrimPrefix(strings.TrimPrefix(folder,"~"),"/"))
 }
 folder, err := filepath.Abs(folder); if err != nil { return err }
 if a.downloader=="" { return errors.New("yt-dlp is missing. Run the setup script.") }
 for _, tool := range []string{"ffmpeg","ffprobe"} {
  if _,err := exec.LookPath(tool); err != nil { return fmt.Errorf("%s is missing. Run the setup script.",tool) }
 }
 a.mu.Lock()
 if a.status.Busy { a.mu.Unlock(); return errors.New("A download is already running.") }
 if err := os.MkdirAll(folder,0755); err != nil { a.mu.Unlock(); return err }
 ctx,cancel := context.WithCancel(context.Background())
 a.cancel=cancel
 a.finished=make(chan struct{})
 finished := a.finished
 a.status=state{Busy:true,Total:len(links),Folder:folder,Message:"Starting…",Log:[]string{fmt.Sprintf("New batch: %d links • %s • %s",len(links),r.Format,r.Quality)}}
 a.mu.Unlock()
 if rejected>0 { a.appendLog(fmt.Sprintf("Skipped %d invalid links.",rejected)) }
 if _,err:=exec.LookPath("deno"); err!=nil { a.appendLog("Deno was not detected; YouTube extraction may require a compatible JavaScript runtime.") }
 go a.run(ctx,r,links,folder,finished)
 return nil
}
func (a *app) run(ctx context.Context,r request, links []string, folder string, finished chan struct{}) {
 defer close(finished)
 defer func(){
  a.mu.Lock(); defer a.mu.Unlock()
  a.status.Busy=false
  if ctx.Err()!=nil { a.status.Message="Stopped" } else { a.status.Message=fmt.Sprintf("Finished: %d succeeded, %d failed",a.status.Success,a.status.Failed) }
  a.cancel=nil
 }()
 for i,link := range links {
  if ctx.Err()!=nil { break }
  a.mu.Lock(); a.status.Message=fmt.Sprintf("Processing link %d of %d",i+1,len(links)); a.mu.Unlock()
  a.appendLog(fmt.Sprintf("[%d/%d] %s",i+1,len(links),link))
  cmd:=exec.CommandContext(ctx,a.downloader,commandArgs(r,link,folder)...)
  configureProcess(cmd)
  cmd.WaitDelay=5*time.Second
  cmd.Env=append(os.Environ(),"PYTHONIOENCODING=utf-8")
  output,err:=cmd.StdoutPipe()
  if err==nil {
   cmd.Stderr=cmd.Stdout
   err=cmd.Start()
   if err==nil {
    scanner:=bufio.NewScanner(output)
    scanner.Buffer(make([]byte,4096),1024*1024)
    for scanner.Scan(){a.appendLog(scanner.Text())}
    if scanErr:=scanner.Err(); scanErr!=nil {a.appendLog("Log: "+scanErr.Error())}
    err=cmd.Wait()
   }
  }
  if ctx.Err()!=nil {a.appendLog("Stopped by user."); break }
  a.mu.Lock()
  a.status.Done++
  if err!=nil {a.status.Failed++} else {a.status.Success++}
  a.mu.Unlock()
  if err!=nil {a.appendLog("Failed: "+err.Error())} else {a.appendLog("Completed.")}
 }
}
func (a *app) stop() {
 a.mu.Lock(); defer a.mu.Unlock()
 if a.cancel!=nil { a.status.Message="Stopping…"; a.cancel() }
}
func jsonReply(w http.ResponseWriter,code int,value any) {w.Header().Set("Content-Type","application/json");w.WriteHeader(code);_ = json.NewEncoder(w).Encode(value)}
func bad(w http.ResponseWriter,err error){jsonReply(w,400,map[string]string{"error":err.Error()})}
func (a *app) handler(w http.ResponseWriter,r *http.Request) {
 if r.Host!=a.host {http.Error(w,"Invalid host",403);return}
 w.Header().Set("Cache-Control","no-store")
 w.Header().Set("X-Content-Type-Options","nosniff")
 w.Header().Set("Referrer-Policy","no-referrer")
 w.Header().Set("Content-Security-Policy","default-src 'self'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
 if r.Method=="GET" && r.URL.Path=="/" {
  w.Header().Set("Content-Type","text/html; charset=utf-8")
  _,_=io.WriteString(w,strings.ReplaceAll(page,"__SESSION_TOKEN__",a.token));return
 }
 if !strings.HasPrefix(r.URL.Path,"/api/") || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Session-Token")),[]byte(a.token))!=1 {http.Error(w,"Forbidden",403);return}
 if r.Method=="GET" && r.URL.Path=="/api/status" {jsonReply(w,200,a.snapshot());return}
 if r.Method!="POST"{http.Error(w,"Method not allowed",405);return}
 switch r.URL.Path {
 case "/api/start":
  var input request
  dec:=json.NewDecoder(http.MaxBytesReader(w,r.Body,1024*1024))
  if err:=dec.Decode(&input);err!=nil{bad(w,err);return}
  if err:=a.start(input);err!=nil{bad(w,err);return}
 case "/api/stop":a.stop()
 case "/api/open":
  var input struct{Folder string `json:"folder"`}
  if err:=json.NewDecoder(http.MaxBytesReader(w,r.Body,8192)).Decode(&input);err!=nil{bad(w,err);return}
  folder:=strings.TrimSpace(input.Folder)
  if folder==""{bad(w,errors.New("Choose a folder."));return}
  var err error
  folder,err=filepath.Abs(folder);if err!=nil{bad(w,err);return}
  if err=os.MkdirAll(folder,0755);err!=nil{bad(w,err);return}
  if err=openFolder(folder);err!=nil{bad(w,err);return}
 case "/api/quit":
  a.stop(); a.quitOnce.Do(func(){close(a.quit)})
 default:http.NotFound(w,r);return
 }
 jsonReply(w,200,map[string]bool{"ok":true})
}
func openFolder(dir string) error {
 var cmd *exec.Cmd
 switch runtime.GOOS {case "windows":cmd=exec.Command("explorer.exe",dir);case "darwin":cmd=exec.Command("open",dir);default: cmd=exec.Command("xdg-open",dir)}
 if err:=cmd.Start();err!=nil{return err};go func(){_ = cmd.Wait()}();return nil
}
func browser(address string) error {
 var cmd *exec.Cmd
 switch runtime.GOOS {case "windows":cmd=exec.Command("rundll32.exe","url.dll,FileProtocolHandler",address);case "darwin":cmd=exec.Command("open",address);default:cmd=exec.Command("xdg-open",address)}
 if err:=cmd.Start();err!=nil{return err};go func(){_ = cmd.Wait()}();return nil
}
func main() {
 exe,err:=os.Executable();if err!=nil{log.Fatal(err)}
 home,_:=os.UserHomeDir()
 extra:=[]string{filepath.Join(filepath.Dir(exe),"bin"),filepath.Join(home,".local","bin"),filepath.Join(home,".deno","bin"),os.Getenv("PATH")}
 _=os.Setenv("PATH",strings.Join(extra,string(os.PathListSeparator)))
 downloader,_:=exec.LookPath("yt-dlp")
 var secret [32]byte;if _,err=rand.Read(secret[:]);err!=nil{log.Fatal(err)}
 listen,err:=net.Listen("tcp4","127.0.0.1:0");if err!=nil{log.Fatal(err)}
 host:=listen.Addr().String()
 a:=&app{token:hex.EncodeToString(secret[:]),host:host,downloader:downloader,quit:make(chan struct{}),status:state{Message:"Ready",Folder:filepath.Join(home,"Music","YouTube Audio"),Log:[]string{}}}
 s:=&http.Server{Handler:http.HandlerFunc(a.handler),ReadHeaderTimeout:5*time.Second,ReadTimeout:15*time.Second,WriteTimeout:15*time.Second,MaxHeaderBytes:8192}
 go func(){if err:=s.Serve(listen);err!=nil && !errors.Is(err,http.ErrServerClosed){log.Print(err);a.quitOnce.Do(func(){close(a.quit)})}}()
 address:="http://"+host
 fmt.Println("YouTube Audio Toolkit —",address)
 fmt.Println("Close using the Quit button or Ctrl+C.")
 if err:=browser(address);err!=nil{fmt.Println("Open the URL manually:",err)}
 signals:=make(chan os.Signal,1);signal.Notify(signals,os.Interrupt)
 select{case <-a.quit:case <-signals:}
 a.stop()
 a.mu.Lock();done:=a.finished;a.mu.Unlock()
 if done!=nil {select{case <-done:case <-time.After(7*time.Second):}}
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second);defer cancel()
 _=s.Shutdown(ctx)
}
