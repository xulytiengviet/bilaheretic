// SPDX-License-Identifier: AGPL-3.0-or-later
package main

import (
 "bytes"
 "crypto/sha256"
 "embed"
 "encoding/json"
 "fmt"
 "io"
 "io/fs"
 "log"
 "net/http"
 "os"
 "strings"
 "time"
)

//go:embed web/*
var assets embed.FS
const addr = "127.0.0.1:8765"
const engine = "http://127.0.0.1:8081/v1/chat/completions"

type message struct { Role string `json:"role"`; Content string `json:"content"` }
type request struct { Messages []message `json:"messages"` }
type completion struct { Choices []struct { Message message `json:"message"` } `json:"choices"` }
func output(w http.ResponseWriter, status int, value any) {
 w.Header().Set("Content-Type","application/json; charset=utf-8")
 w.WriteHeader(status); _ = json.NewEncoder(w).Encode(value)
}
func fail(w http.ResponseWriter, status int, msg string) { output(w,status,map[string]string{"error":msg}) }
func localClient() *http.Client {
 return &http.Client{Timeout:120*time.Second, Transport:&http.Transport{Proxy:nil, MaxIdleConns:2, IdleConnTimeout:30*time.Second}, CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
}
func handler(client *http.Client, endpoint string) http.Handler {
 mux:=http.NewServeMux()
 web,_:=fs.Sub(assets,"web")
 mux.Handle("GET /",http.FileServer(http.FS(web)))
 slots:=make(chan struct{},1)
 mux.HandleFunc("POST /api/chat",func(w http.ResponseWriter,r *http.Request){
  if r.Header.Get("Origin")!="http://"+addr { fail(w,403,"Origin rejected"); return }
  if !strings.HasPrefix(r.Header.Get("Content-Type"),"application/json") { fail(w,415,"Expected JSON"); return }
  r.Body=http.MaxBytesReader(w,r.Body,65536)
  dec:=json.NewDecoder(r.Body); dec.DisallowUnknownFields()
  var q request
  if dec.Decode(&q)!=nil || dec.Decode(new(any))!=io.EOF || len(q.Messages)==0 || len(q.Messages)>24 { fail(w,400,"Invalid messages"); return }
  for i,m:=range q.Messages {
   expected:="user"; if i%2==1 { expected="assistant" }
   if m.Role!=expected || strings.TrimSpace(m.Content)=="" || len(m.Content)>16000 { fail(w,400,"Invalid message role or length"); return }
  }
  if q.Messages[len(q.Messages)-1].Role!="user" { fail(w,400,"Last message must be user"); return }
  select { case slots<-struct{}{}: defer func(){<-slots}(); default: fail(w,429,"Local engine busy");return }
  payload,_:=json.Marshal(map[string]any{"model":"bila-local","messages":q.Messages,"max_tokens":512,"temperature":0.7,"stream":false})
  req,err:=http.NewRequestWithContext(r.Context(),http.MethodPost,endpoint,bytes.NewReader(payload))
  if err!=nil { fail(w,500,"Request setup failed");return }
  req.Header.Set("Content-Type","application/json")
  resp,err:=client.Do(req)
  if err!=nil { fail(w,502,"Local engine unavailable; start llama-server");return }
  defer resp.Body.Close()
  if resp.StatusCode!=200 { fail(w,502,"Local engine returned an error");return }
  raw,err:=io.ReadAll(io.LimitReader(resp.Body,1048577))
  var c completion
  if err!=nil || len(raw)>1048576 || json.Unmarshal(raw,&c)!=nil || len(c.Choices)==0 || strings.TrimSpace(c.Choices[0].Message.Content)=="" { fail(w,502,"Invalid engine response");return }
  output(w,200,map[string]string{"answer":c.Choices[0].Message.Content})
 })
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("X-Content-Type-Options","nosniff")
  w.Header().Set("Cache-Control","no-store")
  w.Header().Set("Content-Security-Policy","default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
  if r.Host!=addr { fail(w,403,"Host rejected");return }
  mux.ServeHTTP(w,r)
 })
}
func hash(path string) error {
 f,err:=os.Open(path);if err!=nil{return err};defer f.Close()
 h:=sha256.New();if _,err=io.Copy(h,f);err!=nil{return err}
 fmt.Printf("%x  %s\n",h.Sum(nil),path);return nil
}
func main(){
 if len(os.Args)==3 && os.Args[1]=="hash" {if err:=hash(os.Args[2]);err!=nil{log.Fatal(err)};return}
 if len(os.Args)!=1{log.Fatal("usage: bila [hash FILE]")}
 s:=&http.Server{Addr:addr,Handler:handler(localClient(),engine),ReadHeaderTimeout:5*time.Second,ReadTimeout:10*time.Second,WriteTimeout:130*time.Second,IdleTimeout:30*time.Second,MaxHeaderBytes:16384}
 log.Printf("BilaHeretic local: http://%s",addr)
 log.Fatal(s.ListenAndServe())
}
