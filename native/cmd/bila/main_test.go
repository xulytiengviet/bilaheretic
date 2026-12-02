package main
import("net/http";"net/http/httptest";"strings";"testing")
func TestHostAndOrigin(t *testing.T){
 h:=handler(localClient(),engine)
 for _,x:=range []struct{host,origin string}{{"evil.example","http://evil.example"},{addr,"http://evil.example"}}{
  r:=httptest.NewRequest("POST","http://"+x.host+"/api/chat",strings.NewReader("{}"));r.Header.Set("Origin",x.origin)
  w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=403{t.Fatalf("got %d",w.Code)}
 }
}
func TestChat(t *testing.T){
 mock:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){if r.Method!="POST"{t.Error("method")};w.Write([]byte(`{"choices":[{"message":{"content":"Xin chào"}}]}`))}));defer mock.Close()
 h:=handler(mock.Client(),mock.URL)
 r:=httptest.NewRequest("POST","http://"+addr+"/api/chat",strings.NewReader(`{"messages":[{"role":"user","content":"Chào"}]}`))
 r.Header.Set("Origin","http://"+addr);r.Header.Set("Content-Type","application/json")
 w:=httptest.NewRecorder();h.ServeHTTP(w,r)
 if w.Code!=200||!strings.Contains(w.Body.String(),"Xin chào"){t.Fatal(w.Code,w.Body.String())}
}
func TestBadMessages(t *testing.T){
 h:=handler(localClient(),engine)
 r:=httptest.NewRequest("POST","http://"+addr+"/api/chat",strings.NewReader(`{"messages":[{"role":"assistant","content":"bad"}]}`))
 r.Header.Set("Origin","http://"+addr);r.Header.Set("Content-Type","application/json")
 w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=400{t.Fatal(w.Code)}
}
